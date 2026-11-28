# Conta e preferencias

Todas as rotas exigem sessao. Mutações exigem cookie CSRF e header `X-CSRF-Token`; obtenha-o em `GET /api/v1/auth/csrf`. As respostas seguem o envelope de erros existente.

- `PATCH /api/v1/auth/me`: recebe `{name?, email?, current_password?}`. Ao mudar o email, senha atual obrigatoria, email normalizado, confirmacao anterior invalidada e novo link enviado e endereco anterior notificado. Retorna `{user}`. Se o envio falhar, use reenvio. Email duplicado: 409 `email_already_registered`. Senha errada: 400 `current_password_invalid`.
- `POST /api/v1/auth/change-password`: `{current_password, new_password}`; retorna 200 `{message}`. Outras sessoes e tokens de recuperacao sao revogados; a sessao atual permanece.
- `DELETE /api/v1/auth/me`: `{password, confirmation}`, confirmacao deve corresponder exatamente ao email atual. Retorna 204, exclui dados em cascata e limpa cookie. Erros: `current_password_invalid`, `confirmation_invalid`.
- Os tres endpoints acima limitam alteracoes sensiveis a 5 tentativas por usuario e 5 por IP em 15 minutos, de forma independente por operacao. Nome sem email nao tem esse limite. 429 `rate_limited` traz `Retry-After`; o contador segue a politica fail-open existente.
- `POST /api/v1/auth/resend-verification` aceita `{email}` mesmo com sessao ativa; resposta 202 generica e limite de 3 por email/hora.
- `GET /api/v1/settings`: retorna `{settings}` com defaults quando nao houver registro. `PATCH` recebe somente os campos alterados, devolve `{settings}` e atualiza cada campo sem revisao. Entrada invalida: 400 `validation_error`.

Defaults: `editor` com `autosave` e `warn_unsaved_changes` verdadeiros, `open_last_step` falso e `last_step` null; `resume_defaults` com `language: "pt-BR"`, `paper_size: "A4"`, `template: "default"`, `contact` vazio, `github_username` vazio e `pdf_filename_pattern: "{nome}-Curriculo"`. A especificacao OpenAPI descreve os campos. URLs de contato devem ser vazias ou HTTP(S), ate 2048 bytes. `last_step` segue `[a-z0-9_-]{1,32}`. O padrao de nome admite apenas placeholders `{nome}`, `{versao}`, `{data}`, sem barras, ponto ou controles; maximo 100 caracteres. A extensao `.pdf` e acrescentada pelo servidor.

Ao criar versao, contatos vazios recebem os defaults; os demais sao preservados. No PDF, `paper_size` e opcional; sem ele usa a preferencia. `version_name` e opcional e alimenta `{versao}`; sem ele o placeholder fica vazio. `{nome}` vem de `personal.full_name` e `{data}` usa a data do servidor. O nome e sanitizado antes de ser incluído em `Content-Disposition`, com `filename` ASCII e `filename*` UTF-8; o CORS expoe esse header. O parametro `username` do importador GitHub continua obrigatorio.

O idioma salvo em `resume_defaults.language` define os titulos, periodos e niveis de proficiencia gerados no PDF (`pt-BR` ou `en`). O servidor preserva o texto digitado no curriculo; ele nao faz traducao automatica do conteudo.
