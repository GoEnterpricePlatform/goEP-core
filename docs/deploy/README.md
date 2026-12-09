# Prepare deployment environments

1. In Dockploy, create separate PostgreSQL databases for `staging` and `prod`. Configure recoverable backups for both.
2. In GitHub, create the `dev`, `staging`, and `prod` environments. Add a `PG_DB_URI` secret to each: optional for `dev`, required for `staging` and `prod`. Configure Required reviewers for `staging` and `prod`.
3. To skip dev migrations, omit `PG_DB_URI` from the `dev` environment. Do not enter a blank value or a space.
4. Before testing changes in staging, take a fresh recoverable backup of prod in Dockploy and restore it to the staging database. The pipeline runs checks and builds the Docker image first. When the staging rehearsal job waits for approval, confirm the restore and approve the job. The pipeline rehearses Lite migrations on a temporary copy. If they pass, the real staging migration job waits for a second approval before changing staging.
5. For a pull request to `prod`, checks and the Docker image build run first, then a migration rehearsal can run; the real database migration is skipped. After merging to `prod`, the push pipeline repeats the checks, image build, and rehearsal. While the rehearsal job waits for approval, take or verify a recoverable prod backup in Dockploy and approve the job. If the rehearsal passes, approve the real prod migration job.

## How this repository deploys

When configured to deploy from this GitHub repository, Railway, Dockploy, or another provider can use the repository's `Dockerfile` as its default image build recipe. This pipeline does not publish an image to a container registry or deploy the app; the provider's GitHub integration handles that separate build and deployment.

The pipeline validates the Docker image immediately after checks and before rehearsal or any real database migration. If the Dockerfile or image build is broken, the database has not been changed. The image is tagged `<owner>/<repo>:<environment>-<run_number>` and exists only on the GitHub runner, so this build is a validation step rather than an artifact for Railway or Dockploy to consume.

The checks and container build are reusable workflows. Temporary rehearsal dumps are deleted and do not replace recoverable Dockploy backups. The Managed migration flavor remains disabled until further notice.
