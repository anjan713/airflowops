-- Seed a few sample environments so the dashboard isn't empty on first boot.
-- Idempotent via ON CONFLICT DO NOTHING on the unique (name) column.

INSERT INTO airflow_environments (
  id, name, namespace, airflow_version, helm_release_name,
  status, scheduler_status, worker_status, webserver_status, worker_pods_running
)
VALUES
  ('11111111-1111-1111-1111-111111111111', 'dev-airflow',          'airflow-dev',          '2.9.3', 'dev-airflow',          'running', 'healthy',  'healthy',  'healthy',  2),
  ('22222222-2222-2222-2222-222222222222', 'prod-airflow',         'airflow-prod',         '2.9.3', 'prod-airflow',         'running', 'healthy',  'healthy',  'healthy',  3),
  ('33333333-3333-3333-3333-333333333333', 'ml-pipeline-airflow',  'airflow-ml-pipeline',  '2.9.3', 'ml-pipeline-airflow',  'running', 'degraded', 'healthy',  'healthy',  1),
  ('44444444-4444-4444-4444-444444444444', 'analytics-airflow',    'airflow-analytics',    '2.9.3', 'analytics-airflow',    'running', 'healthy',  'healthy',  'healthy',  2)
ON CONFLICT (name) DO NOTHING;

INSERT INTO settings (key, value) VALUES
  ('default_namespace_prefix', 'airflow'),
  ('default_airflow_version',  '2.9.3'),
  ('helm_chart_version',       '1.15.0'),
  ('log_retention_days',       '7'),
  ('mcp_enabled',              'true')
ON CONFLICT (key) DO NOTHING;
