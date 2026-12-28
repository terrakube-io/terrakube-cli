-- Only for a disposable 2.34.3 lab. Use a fresh, cancelled test job.
-- psql -v job_id=... -v workspace_id=... -f tests/release-fixtures.sql
-- Create the rows normally supplied by services, without starting a real run.
\set ON_ERROR_STOP on
BEGIN;
SELECT EXISTS (SELECT 1 FROM job
 WHERE id = :'job_id' AND workspace_id = :'workspace_id' AND status = 'cancelled' FOR UPDATE) AS valid_job
\gset
\if :valid_job
\else
DO $$ BEGIN
    RAISE EXCEPTION 'Expected a cancelled job matching job_id and workspace_id';
END $$;
\endif
SELECT gen_random_uuid() AS history_id, gen_random_uuid() AS step_id,
       gen_random_uuid() AS evaluation_id
\gset
INSERT INTO history (id, workspace_id, job_reference, serial, lineage, md5, output)
VALUES (:'history_id', :'workspace_id', :'job_id', 1, 'fixture', '0', '{}');
INSERT INTO step (id, job_id, step_number, name, status)
VALUES (:'step_id', :'job_id', 1, 'review', 'completed');
INSERT INTO policy_evaluation (id, job_id, step_id, status, passed_rules,
 warning_rules, soft_mandatory_violations, hard_mandatory_violations,
 shadow_hard_violations, shadow_soft_violations)
VALUES (:'evaluation_id', :'job_id', :'step_id', 'FAILED', 0, 0, 1, 0, 0, 0);
COMMIT;
\echo HISTORY_ID=:history_id STEP_ID=:step_id EVALUATION_ID=:evaluation_id
