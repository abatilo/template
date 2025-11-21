# ops (Terraform placeholder)

Use this directory if you manage infrastructure with Terraform. Suggested layout:
- Root configs in `ops/` for each environment.
- Reusable modules in `ops/modules/*`.
- Run `mise run tf` (initializes and plans via `.mise.toml`).
- Commit `.terraform.lock.hcl`; ignore `.terraform/` and state files.

If you don’t use Terraform, you can delete this folder.
