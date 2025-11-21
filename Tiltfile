allow_k8s_contexts("kind-template")

load('ext://helm_remote', 'helm_remote')

# Minimal stack: Postgres. Extend with NATS/Redis/etc as needed.
helm_remote("postgresql",
  repo_name="bitnami",
  repo_url="https://charts.bitnami.com/bitnami",
  version="16.6.6",
  set=[
    "auth.postgresPassword=local_password",
  ]
)

k8s_resource("postgresql", port_forwards=["5432"])
