# Fork da FlagLab

Fork de [gosom/google-maps-scraper](https://github.com/gosom/google-maps-scraper) (MIT),
usado pela prospecção do painel (`flaglab-backend/painel/prospeccao_gmaps.py`).

- Cada push na `main` publica a imagem no ECR
  `513954799038.dkr.ecr.sa-east-1.amazonaws.com/flaglab/google-maps-scraper:<sha>`
  (`.github/workflows/ecr.yml`). O Terraform está em `flaglab-iac/backend/ecr.tf`.
- A imagem roda na VPS como o serviço `gmaps` do compose do backend: rede interna, sem
  porta publicada (a API REST do gosom não tem autenticação). Para atualizar, troque a tag
  no `docker-compose.yml` do backend. A pipeline do backend faz o deploy.
- Para trazer o que mudou no upstream: `gh repo sync flag-lab/google-maps-scraper`, e o
  push dispara uma imagem nova. Teste uma busca pequena antes de trocar a tag na VPS.
- O `publish.yml` do upstream (Docker Hub) foi removido.
