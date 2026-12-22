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

## Correção na biblioteca scrapemate

`third_party/scrapemate` é a scrapemate v1.4.0 (MIT) com uma correção, ligada pelo
`replace` no fim do `go.mod`. Os Dockerfiles copiam essa pasta antes do `go mod download`.

- O defeito (da v1.4.0 até a v1.6.0): o relógio de inatividade começa no tempo zero. Se o
  primeiro job de uma busca, que rola a lista do Maps, passa de um minuto, a checagem de
  inatividade encerra a busca e a lista inteira se perde. O painel recebe a busca como
  concluída e vazia, e no log aparece `inactivity timeout: 0001-01-01`.
- A correção: até o primeiro job terminar, a inatividade conta a partir do início. Ela está
  no `scrapemate.go`, marcada com `FlagLab:`. O resto da pasta é igual ao original.
- Os testes `Test_inactivity_*` em `runner/webrunner` falham sem a correção.
- Ao trazer o upstream: se o `go.mod` dele pedir outra versão da scrapemate, copie a versão
  nova para `third_party/scrapemate` e reaplique a correção. Se a própria scrapemate tiver
  corrigido, apague a pasta e o `replace`.
