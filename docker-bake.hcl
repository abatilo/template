variable "GITHUB_SHA" { default = "latest" }

group "default" {
  targets = ["template"]
}

target "template" {
  context = "."
  dockerfile = "Dockerfile"
  target = "with-frontend"
  args = {
    app = "template"
  }
  output = [
    "type=image,oci-mediatypes=true,compression=zstd,compression-level=22,force-compression=true",
  ]
  tags = [
    "ghcr.io/abatilo/template:${GITHUB_SHA}",
  ]
}
