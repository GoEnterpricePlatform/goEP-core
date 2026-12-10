# GitHub Actions: workflow reference

## Checks

`checks.yml` is reusable by `dev.yml`, `staging.yml`, and `prod.yml`. Its steps run Go tests, compile the production API binary, and apply the Lite migration chain to an empty temporary PostgreSQL database, in that order.

`workflow_dispatch` makes **CI checks** manually runnable from GitHub Actions. GitHub shows the Run workflow button when the file exists on the default branch; the UI lets you select a branch or tag. The manual run executes only the jobs in `checks.yml`, even if you select `staging` or `prod`. The environment workflows do not declare `workflow_dispatch`, so this does not launch their migrations or image builds. [GitHub: manually running a workflow](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow)

## Events and job dependencies

- A PR targeting `dev`, `staging`, or `prod` runs checks. PRs to `staging` and `prod` also rehearse migrations against a temporary copy of the current environment database, after its environment approval.
- A merge updates the target branch and causes a separate `push` run. That run repeats checks, builds the Docker image, rehearses migrations, and may then apply migrations to the hosted database.
- A direct push to an environment branch starts the same push pipeline. A push to a feature branch does not match the branch filters.

`needs` connects jobs: a job starts only after its listed dependency succeeds. `if: github.event_name == 'push'` limits migrations against the hosted database to pushes. Pull requests still run the Docker image build and can rehearse against a temporary database copy, but they cannot change the hosted schema.

## Environment jobs

- **Dev:** on a push, checks and the Docker image build run first. `migrate-dev` uses the `dev` environment's optional `PG_DB_URI`; if the secret is absent, the migration step is skipped.
- **Staging:** checks and the Docker image build finish before `rehearse-staging` waits for approval. During the pause, manually make a recoverable prod backup in Dockploy and restore it to staging. After approval, the job dumps current staging and rehearses Lite on a temporary copy. A successful rehearsal allows `migrate-staging` to request a second approval; only then can it apply Lite to the hosted staging database.
- **Prod:** checks and the Docker image build finish before `rehearse-prod` waits for approval. Make or verify a recoverable prod backup in Dockploy before approving. The job tests Lite against a temporary copy. On a PR, this is only a rehearsal; `migrate-prod` is skipped. After merge, the push pipeline repeats the rehearsal, then `migrate-prod` requests approval and applies Lite to hosted prod.

Each job that references an environment waits for that environment's protection rules before starting and accessing its secrets. Staging and prod ask for approval before rehearsal and again before the real migration on push. The temporary dump is deleted and is not a recoverable backup. Approve PR rehearsals only for changes you trust, because the job can access the environment secret to create its dump.

### Rehearsal database variables

- `SOURCE_PG_DB_URI` is the hosted environment database used by `pg_dump` as the source.
- `REHEARSAL_PG_DB_URI` is the temporary PostgreSQL service's destination, used by `pg_restore`.
- `PG_DB_URI` is also set to that same temporary destination because the migration program expects this variable name. It deliberately points away from the hosted database during rehearsal. The real migration job gets the environment's hosted `PG_DB_URI` instead.

The backup script runs PostgreSQL client tools in a temporary Docker container. It dumps the source, restores that dump to the temporary service, and stops on errors. The rehearsal runs Lite against the temporary `PG_DB_URI`. Cleanup uses `if: always()` so the runner's dump file is removed even when an earlier step fails; the temporary PostgreSQL service is discarded when its job ends.

### Data sensitivity and masking

The rehearsal currently copies the source database contents as-is. **No masking, anonymization, or synthetic-data replacement is performed.** In staging, the source is the staging database; if staging was restored from prod, the dump therefore contains prod data. In prod, the source is prod itself. The dump is temporarily present on the GitHub-hosted runner and restored into its temporary PostgreSQL service. The workflow deletes the dump at the end of the job and does not upload it as an artifact, but this cleanup does not mean the data was masked before the runner processed it.

Designing and implementing a masking or anonymization step is still pending. Until that is addressed, treat rehearsal access and approval as access to real database contents. Revisit this before broadening access to contributors or changing where rehearsals run.

## Permissions and concurrency

`permissions: contents: read` limits the automatic `GITHUB_TOKEN` to reading repository contents for checkout. The workflows do not need token permissions to write code or publish packages.

`concurrency.group` identifies runs sharing a ref (for example, pushes to `staging`). This prevents two runs for that ref from changing the same database at the same time. `cancel-in-progress: false` keeps an active run from being canceled by a new run. `queue: max` keeps up to 100 pending runs instead of replacing an older pending run with a newer one. GitHub processes queued runs in order of when they began waiting, which may not exactly match dispatch order. [GitHub: workflow concurrency](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#concurrency)

`github.ref_name` is the short branch or tag name. On an unmerged PR it is `<number>/merge`; the workflow `run-name` uses `github.head_ref` for PRs so the Actions list shows the feature branch instead. [GitHub: contexts](https://docs.github.com/en/actions/reference/workflows-and-actions/contexts#github-context)

## Local Docker image

`container-build.yml` runs after checks and before environment database rehearsals or migrations. It makes a lowercase tag `<owner>/<repo>:<environment>-<run_number>`, then runs `docker build --tag "$image_tag" .`. `--tag` assigns the image name; `.` sends the repository root as the build context, using its `Dockerfile` and `.dockerignore`. The image remains on the runner and is not pushed to a registry. This ordering catches Dockerfile failures before database changes.

When configured to deploy from this GitHub repository, Railway, Dockploy, or another provider can use its Dockerfile as the default image build recipe. These workflows stop at validating a local image: they do not publish it for the provider or trigger a deployment. [Docker: `docker build` CLI](https://docs.docker.com/reference/cli/docker/image/build/) · [Docker: build context](https://docs.docker.com/build/concepts/context/)

## Production improvement to consider

The prod PR rehearsal needs access to a prod database URI to take its snapshot. Required reviewers gate that access, but they do not inspect or sanitize PR code. For less-trusted PR contributors, use a separate protected rehearsal environment with a read-only URI; keep the write-capable `PG_DB_URI` exclusive to `migrate-prod`.

Configure `PG_DB_URI` separately in `dev`, `staging`, and `prod`. It is optional in `dev` and required in `staging` and `prod`. Omit it in `dev` to skip dev migrations.
