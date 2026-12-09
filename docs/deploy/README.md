# Prepare deployment environments

1. In Dockploy, create separate PostgreSQL databases for `staging` and `prod`. Configure recoverable backups for both.
2. In GitHub, create the `dev`, `staging`, and `prod` environments. Add a `PG_DB_URI` secret to each: optional for `dev`, required for `staging` and `prod`. Configure Required reviewers for `staging` and `prod`.
3. To skip dev migrations, omit `PG_DB_URI` from the `dev` environment. Do not enter a blank value or a space.
4. Before testing changes in staging, take a fresh recoverable backup of prod in Dockploy and restore it to the staging database. When the staging rehearsal job waits for approval, confirm the restore and approve the job. The pipeline rehearses Lite migrations on a temporary copy. If they pass, the real staging migration job waits for a second approval before changing staging; the local image is built last.
5. For a pull request to `prod`, checks and a migration rehearsal can run, but the real database migration and image build are skipped. After merging to `prod`, the push pipeline repeats the checks and rehearsal. While the rehearsal job waits for approval, take or verify a recoverable prod backup in Dockploy and approve the job. If the rehearsal passes, approve the real prod migration job; the local image is built last.

The checks and container build are reusable workflows. Each image is tagged `<owner>/<repo>:<environment>-<run_number>`. Images stay on the runner: they are not published to Docker Hub and do not trigger a Dockploy redeploy. Temporary rehearsal dumps are deleted and do not replace recoverable Dockploy backups. The Managed migration flavor remains disabled until further notice.
