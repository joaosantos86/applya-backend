# Applya Backend

🇺🇸 · [🇧🇷](#português-brasileiro)

Applya is a Go API for tailoring a resume to different jobs. Each user edits a base resume, creates independent versions, imports projects from public GitHub repositories, and exports a draft or saved version as an A4 PDF.

## Run locally

1. Install Go 1.27.4+, PostgreSQL 16+, and the [Goose CLI](https://github.com/pressly/goose). Create an empty database named `applya` owned by your local database user.
2. Copy `.env.example` to `.env`. Set these three values, replacing `USER` and `PASSWORD` with your PostgreSQL credentials. The example assumes the frontend runs on port 5173.

   ```dotenv
   DATABASE_URL=postgres://USER:PASSWORD@localhost:5432/applya?sslmode=disable
   CORS_ALLOWED_ORIGINS=http://localhost:5173
   FRONTEND_URL=http://localhost:5173
   ```

3. From the repository root, apply the migrations and start the API in PowerShell. Goose and the API must use the same database.

   ```powershell
   $env:GOOSE_DRIVER = 'postgres'
   $env:GOOSE_DBSTRING = ((Get-Content .env | Where-Object { $_ -match '^DATABASE_URL=' }) -split '=', 2)[1]
   goose -dir db/migrations up
   .\scripts\run.ps1
   ```

4. Open `http://localhost:8080/health` and check for `{"status":"ok"}`. Register an account and open the verification link printed in the local API log. After signing in, `GET /api/v1/workspace` returns the base resume and its versions.

## Connect the frontend

Send requests with `credentials: 'include'` so the browser sends the session cookie. Before a write, call `GET /api/v1/auth/csrf` and send the returned `csrf_token` in the `X-CSRF-Token` header. Fetch a fresh token after login.

| Task | Request |
| --- | --- |
| Edit the base resume | `PATCH /api/v1/resumes/base` |
| Create a version from the base | `POST /api/v1/resumes/versions` |
| Preview GitHub projects and skills | `GET /api/v1/resumes/imports/github?username=octocat` |
| Download a PDF | `POST /api/v1/resumes/export/pdf` |

For PDF export, send the resume’s `data` object directly as JSON, including any unsaved edits. The response is an `application/pdf` download. The endpoint accepts up to 512 KiB and allows 10 attempts per minute per user. [PDF contract and example](docs/openapi.yaml)

## Production

Set `APP_ENV=production`, use HTTPS for `FRONTEND_URL` and each origin in `CORS_ALLOWED_ORIGINS`, and apply migrations before starting the API. For deployments where the frontend and API are on different sites, set `COOKIE_SAMESITE=none`.

Choose `EMAIL_PROVIDER=resend` with `EMAIL_API_KEY` and `EMAIL_FROM`, or `EMAIL_PROVIDER=smtp` with `EMAIL_FROM`, `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, and `SMTP_PASSWORD`. An optional server-side `GITHUB_TOKEN` gives repository imports an authenticated GitHub quota.

Run the unit tests with `go test ./...`.

## License

[MIT](LICENSE)

---

## Português brasileiro

[🇺🇸](#applya-backend) · 🇧🇷

O Applya é uma API em Go para adaptar currículos a diferentes vagas. Cada usuário pode editar seu currículo-base, criar versões independentes, importar projetos de repositórios públicos do GitHub e exportar um rascunho ou uma versão salva em PDF A4.

### Executar localmente

1. Instale o Go 1.27.4 ou superior, o PostgreSQL 16 ou superior e a [CLI do Goose](https://github.com/pressly/goose). Crie um banco de dados vazio chamado `applya` e defina seu usuário local do PostgreSQL como proprietário.
2. Copie `.env.example` para `.env` e preencha as três variáveis abaixo. Substitua `USER` e `PASSWORD` pelas suas credenciais do PostgreSQL. Neste exemplo, o frontend roda na porta 5173.

   ```dotenv
   DATABASE_URL=postgres://USER:PASSWORD@localhost:5432/applya?sslmode=disable
   CORS_ALLOWED_ORIGINS=http://localhost:5173
   FRONTEND_URL=http://localhost:5173
   ```

3. Abra o PowerShell na raiz do repositório, aplique as migrations e inicie a API. O Goose e a API devem usar o mesmo banco.

   ```powershell
   $env:GOOSE_DRIVER = 'postgres'
   $env:GOOSE_DBSTRING = ((Get-Content .env | Where-Object { $_ -match '^DATABASE_URL=' }) -split '=', 2)[1]
   goose -dir db/migrations up
   .\scripts\run.ps1
   ```

4. Acesse `http://localhost:8080/health` e confira se a resposta é `{"status":"ok"}`. Cadastre uma conta e abra o link de confirmação exibido no log local da API. Após o login, `GET /api/v1/workspace` retorna o currículo-base e suas versões.

### Conectar o frontend

Use `credentials: 'include'` nas requisições para que o navegador envie o cookie de sessão. Antes de uma operação de escrita, chame `GET /api/v1/auth/csrf` e envie o valor de `csrf_token` no cabeçalho `X-CSRF-Token`. Obtenha um novo token após o login.

| Ação | Requisição |
| --- | --- |
| Editar o currículo-base | `PATCH /api/v1/resumes/base` |
| Criar uma versão a partir do currículo-base | `POST /api/v1/resumes/versions` |
| Consultar a prévia de projetos e habilidades do GitHub | `GET /api/v1/resumes/imports/github?username=octocat` |
| Baixar o currículo em PDF | `POST /api/v1/resumes/export/pdf` |

Para exportar o PDF, envie o objeto `data` do currículo diretamente no corpo da requisição, em JSON, incluindo as alterações ainda não salvas. A resposta é um arquivo `application/pdf` para download. O limite é de 512 KiB por requisição e 10 tentativas por minuto por usuário. [Contrato e exemplo de exportação](docs/openapi.yaml)

### Produção

Defina `APP_ENV=production`, use HTTPS em `FRONTEND_URL` e em cada origem de `CORS_ALLOWED_ORIGINS` e aplique as migrations antes de iniciar a API. Se o frontend e a API estiverem em sites diferentes, defina `COOKIE_SAMESITE=none`.

Para enviar e-mails pelo Resend, configure `EMAIL_PROVIDER=resend`, `EMAIL_API_KEY` e `EMAIL_FROM`. Para usar SMTP, configure `EMAIL_PROVIDER=smtp`, `EMAIL_FROM`, `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME` e `SMTP_PASSWORD`. Para usar a cota autenticada do GitHub na importação de repositórios, configure também a variável opcional `GITHUB_TOKEN` no servidor.

Execute os testes unitários com `go test ./...`.

### Licença

[MIT](LICENSE)
