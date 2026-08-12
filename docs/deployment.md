# Deployment

Deploy the API and worker from the same Dockerfile with build argument `TARGET=api` or `TARGET=worker`. Supply portable `DATABASE_URL` and `REDIS_URL`; hobby/free providers can sleep and are not highly available. Back up with `task db:backup` before releases.
