# Exportação em PDF

O backend usa `github.com/go-pdf/fpdf` para gerar páginas A4 em memória e `golang.org/x/image/font/gofont` para incorporar fontes ao PDF. A biblioteca padrão de Go não oferece composição de PDFs. As fontes embutidas permitem renderizar os acentos do português sem instalar fontes no servidor.

O editor envia as seções do documento para que a exportação também inclua alterações ainda não salvas. O backend aplica a validação de currículos e renderiza links como texto. A exportação não grava o documento no banco.
