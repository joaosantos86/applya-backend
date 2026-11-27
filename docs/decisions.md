# Exportação em PDF

O backend usa `github.com/go-pdf/fpdf` para gerar páginas A4 em memória e `golang.org/x/image/font/gofont` para incorporar fontes ao PDF. A biblioteca padrão de Go não oferece composição de PDFs. As fontes embutidas permitem renderizar os acentos do português sem instalar fontes no servidor.

O editor envia as seções do documento para que a exportação também inclua alterações ainda não salvas. O backend aplica a validação de currículos e renderiza links como texto. A exportação não grava o documento no banco.


# Implantação em produção

Defina `APP_ENV=production`, use HTTPS em `FRONTEND_URL` e em cada origem de `CORS_ALLOWED_ORIGINS` e aplique as migrations antes de iniciar a API. Se o frontend e a API estiverem em sites diferentes, defina `COOKIE_SAMESITE=none`.

O envio de e-mail exige `EMAIL_PROVIDER=resend` com `EMAIL_API_KEY` e `EMAIL_FROM`, ou `EMAIL_PROVIDER=smtp` com `EMAIL_FROM`, `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME` e `SMTP_PASSWORD`. A variável opcional `GITHUB_TOKEN` dá à importação do GitHub a cota autenticada.
