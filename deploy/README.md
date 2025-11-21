# deploy (Kustomize placeholder)

Use this directory if you prefer Kustomize for Kubernetes manifests.
- Put shared bases in `deploy/components/*`.
- Create environment overlays under `deploy/overlays/<env>` (dev/stage/prod) to set image tags, secrets, and ingress hosts.
- Wire the image tag from `docker-bake.hcl` (default `${GITHUB_SHA}` or `latest`) in `kustomization.yaml` patches.

If you don’t use Kustomize, feel free to delete this folder.
