job "dalumn" {
  type = "service"

  group "dalumn" {
    network {
      port "http" {}
    }

    service {
      name     = "dalumn"
      port     = "http"
      provider = "nomad"
      tags = [
        "traefik.enable=true",
        "traefik.http.routers.dalumn.rule=Host(`dalumn.datasektionen.se`)",
        "traefik.http.routers.dalumn.tls.certresolver=default",
      ]
    }

    task "migrate" {
      driver = "docker"

      lifecycle {
        hook    = "prestart"
        sidecar = false
      }

      config {
        image      = var.image_tag
        entrypoint = ["/usr/local/bin/dalumn-migrate"]
        args       = ["up"]
      }

      template {
        data        = <<ENV
{{ with nomadVar "nomad/jobs/dalumn" }}
DATABASE_URL=postgresql://dalumn:{{ .database_password }}@postgres.dsekt.internal:5432/dalumn?sslmode=disable
{{ end }}
ENV
        destination = "local/.env"
        env         = true
      }

      resources {
        memory = 64
      }
    }

    task "dalumn" {
      driver = "docker"

      config {
        image = var.image_tag
        ports = ["http"]
      }

      template {
        data        = <<ENV
{{ with nomadVar "nomad/jobs/dalumn" }}
DATABASE_URL=postgresql://dalumn:{{ .database_password }}@postgres.dsekt.internal:5432/dalumn?sslmode=disable
APP_SECRET_KEY={{ .app_secret_key }}
HIVE_API_TOKEN={{ .hive_api_token }}
OIDC_CLIENT_SECRET={{ .oidc_client_secret }}
SPAM_API_KEY={{ .spam_api_key }}
{{ end }}
APP_ENV=production
SERVER_PORT={{ env "NOMAD_PORT_http" }}
SERVER_URL=https://dalumn.datasektionen.se
HIVE_BASE_URL=https://hive.datasektionen.se/api/v1
SSO_BASE_URL=http://sso.nomad.dsekt.internal
SPAM_BASE_URL=https://spam.datasektionen.se
OIDC_PROVIDER=https://sso.datasektionen.se/op
OIDC_CLIENT_ID=dalumn
OIDC_REDIRECT_URL=https://dalumn.datasektionen.se/auth/callback
ENV
        destination = "local/.env"
        env         = true
      }

      resources {
        memory = 128
      }
    }
  }
}

variable "image_tag" {
  type    = string
  default = "ghcr.io/datasektionen/dalumn:latest"
}
