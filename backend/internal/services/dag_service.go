package services

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/anjan713/airflowops/backend/internal/airflow"
	"github.com/anjan713/airflowops/backend/internal/models"
	"github.com/anjan713/airflowops/backend/internal/repositories"
)

const MaxDAGFileBytes = 1 << 20 // 1 MiB

var (
	ErrUnsupportedFileType = errors.New("unsupported file type")
	ErrFileTooLarge        = errors.New("file too large")
	ErrEnvironmentNotReady = errors.New("environment is not running")
)

var (
	dagIDRegex = regexp.MustCompile(`(?m)^\s*(?:dag_id|"dag_id"|'dag_id')\s*[:=]\s*["']([A-Za-z0-9_\-\.]+)["']`)
	dagDeclRe  = regexp.MustCompile(`\bDAG\s*\(`)
	importRe   = regexp.MustCompile(`(?m)^\s*from\s+airflow|\bimport\s+airflow\b`)
)

type DAGService struct {
	repo    *repositories.DAGRepo
	envSvc  *EnvironmentService
	airflow airflow.Adapter
	uploads string
}

func NewDAGService(repo *repositories.DAGRepo, envSvc *EnvironmentService, ad airflow.Adapter, uploadsDir string) *DAGService {
	return &DAGService{repo: repo, envSvc: envSvc, airflow: ad, uploads: uploadsDir}
}

type ValidationResult struct {
	Status  string
	Message string
	DAGID   string
}

func (s *DAGService) Validate(content []byte, fallbackName string) ValidationResult {
	if len(content) == 0 {
		return ValidationResult{Status: models.ValidationStatusInvalid, Message: "file is empty"}
	}
	if !importRe.Match(content) {
		return ValidationResult{Status: models.ValidationStatusInvalid, Message: "no airflow import found"}
	}
	if !dagDeclRe.Match(content) {
		return ValidationResult{Status: models.ValidationStatusInvalid, Message: "no DAG(...) declaration found"}
	}

	dagID := extractDAGID(content)
	if dagID == "" {
		base := filepath.Base(fallbackName)
		dagID = strings.TrimSuffix(base, ".py")
	}
	if dagID == "" {
		return ValidationResult{Status: models.ValidationStatusInvalid, Message: "could not determine dag_id"}
	}
	return ValidationResult{Status: models.ValidationStatusValid, Message: "DAG validation passed", DAGID: dagID}
}

func extractDAGID(content []byte) string {
	m := dagIDRegex.FindSubmatch(content)
	if len(m) >= 2 {
		return string(m[1])
	}
	scanner := bufio.NewScanner(bytes.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "DAG(") {
			continue
		}
		for _, q := range []byte{'"', '\''} {
			i := strings.IndexByte(line, q)
			if i < 0 {
				continue
			}
			rest := line[i+1:]
			j := strings.IndexByte(rest, q)
			if j > 0 {
				return rest[:j]
			}
		}
	}
	return ""
}

type UploadResult struct {
	DAG               models.DAG
	ValidationMessage string
}

func (s *DAGService) Upload(ctx context.Context, environmentID uuid.UUID, fileName string, reader io.Reader) (*UploadResult, error) {
	if !strings.HasSuffix(strings.ToLower(fileName), ".py") {
		return nil, ErrUnsupportedFileType
	}
	env, err := s.envSvc.Get(ctx, environmentID)
	if err != nil {
		return nil, err
	}

	limited := io.LimitReader(reader, MaxDAGFileBytes+1)
	content, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("read upload: %w", err)
	}
	if len(content) > MaxDAGFileBytes {
		return nil, ErrFileTooLarge
	}

	envDir := filepath.Join(s.uploads, env.ID.String())
	if err := os.MkdirAll(envDir, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir env uploads: %w", err)
	}

	safeName := safeFileName(fileName)
	dst := filepath.Join(envDir, fmt.Sprintf("%d_%s", time.Now().UnixNano(), safeName))
	if err := os.WriteFile(dst, content, 0o644); err != nil {
		return nil, fmt.Errorf("write dag file: %w", err)
	}

	v := s.Validate(content, safeName)
	dag := &models.DAG{
		ID:                uuid.New(),
		EnvironmentID:     env.ID,
		DAGID:             v.DAGID,
		FileName:          safeName,
		FilePath:          dst,
		ValidationStatus:  v.Status,
		ValidationMessage: v.Message,
		DeployedStatus:    models.DeployStatusNotDeployed,
		CreatedAt:         time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
	}
	if v.Status != models.ValidationStatusValid {
		dag.DAGID = strings.TrimSuffix(safeName, ".py") + "_" + dag.ID.String()[:8]
	}

	if err := s.repo.Create(ctx, dag); err != nil {
		_ = os.Remove(dst)
		return nil, err
	}
	return &UploadResult{DAG: *dag, ValidationMessage: v.Message}, nil
}

func safeFileName(name string) string {
	base := filepath.Base(name)
	base = strings.ReplaceAll(base, " ", "_")
	out := make([]rune, 0, len(base))
	for _, r := range base {
		switch {
		case r >= 'a' && r <= 'z',
			r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9',
			r == '_' || r == '-' || r == '.':
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return "dag.py"
	}
	return string(out)
}

func (s *DAGService) Revalidate(ctx context.Context, id uuid.UUID) (*models.DAG, error) {
	dag, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(dag.FilePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	v := s.Validate(content, dag.FileName)
	if err := s.repo.UpdateValidation(ctx, id, v.Status, v.Message); err != nil {
		return nil, err
	}
	return s.repo.Get(ctx, id)
}

func (s *DAGService) List(ctx context.Context, environmentID *uuid.UUID, status string) ([]models.DAG, error) {
	return s.repo.List(ctx, environmentID, status)
}

func (s *DAGService) Get(ctx context.Context, id uuid.UUID) (*models.DAG, error) {
	return s.repo.Get(ctx, id)
}

func (s *DAGService) Deploy(ctx context.Context, id uuid.UUID) (*models.DAG, error) {
	dag, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if dag.ValidationStatus != models.ValidationStatusValid {
		return nil, fmt.Errorf("%w: dag is not valid", ErrInvalidInput)
	}
	env, err := s.envSvc.Get(ctx, dag.EnvironmentID)
	if err != nil {
		return nil, err
	}
	if env.Status != models.EnvStatusRunning {
		return nil, ErrEnvironmentNotReady
	}

	if err := s.repo.UpdateDeployStatus(ctx, dag.ID, models.DeployStatusDeploying); err != nil {
		return nil, err
	}

	startedAt := time.Now().UTC()
	err = s.airflow.DeployDAG(ctx, env.Namespace, env.HelmReleaseName, dag.DAGID, dag.FilePath)
	completed := time.Now().UTC()
	if err != nil {
		_ = s.repo.UpdateDeployStatus(ctx, dag.ID, models.DeployStatusFailed)
		_ = s.repo.RecordDeployment(ctx, &models.DAGDeployment{
			ID: uuid.New(), DAGID: dag.ID, EnvironmentID: env.ID,
			Status: models.DeployStatusFailed, Message: err.Error(),
			StartedAt: startedAt, CompletedAt: &completed,
		})
		return nil, err
	}
	if err := s.repo.UpdateDeployStatus(ctx, dag.ID, models.DeployStatusDeployed); err != nil {
		return nil, err
	}
	_ = s.repo.RecordDeployment(ctx, &models.DAGDeployment{
		ID: uuid.New(), DAGID: dag.ID, EnvironmentID: env.ID,
		Status: models.DeployStatusDeployed, StartedAt: startedAt, CompletedAt: &completed,
	})
	return s.repo.Get(ctx, dag.ID)
}
