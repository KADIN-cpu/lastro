# Lastro

Sistema interno de **estoque e compras** para almoxarifado: cadastro de produtos e fornecedores, entradas e saídas com saldo em tempo real, inventário, pedidos de compra com fluxo de aprovação e trilha de auditoria completa.

API em **Go** + PostgreSQL, interface em **React + TypeScript**.

![Painel](docs/screenshots/painel.png)

## O que o sistema faz

- **Saldo confiável.** Cada movimentação trava a linha do produto (`SELECT … FOR UPDATE`) e grava o lançamento na mesma transação. Dois estoquistas retirando a última unidade ao mesmo tempo não deixam o saldo negativo.
- **Livro-razão imutável.** Movimentações não são editadas nem apagadas. Correções entram como ajuste de inventário: o usuário informa a contagem física e o sistema calcula a diferença.
- **Pedido de compra com aprovação.** Rascunho → aguardando aprovação → aprovado → recebido. A máquina de estados fica no domínio (`internal/domain/order.go`) e define também *quem* pode mover cada etapa. Ao receber, o estoque é lançado automaticamente e o custo do produto é atualizado com o último preço pago.
- **Perfis de acesso.** Estoquista, gestor e administrador, verificados no servidor (middleware) e refletidos na interface.
- **Auditoria.** Toda alteração grava quem fez, o quê e quando, dentro da mesma transação da mudança.
- **Utilidades do dia a dia.** Busca e filtros com paginação, alerta de itens abaixo do mínimo, exportação CSV que abre direto no Excel em português, validação de CNPJ com dígito verificador, valores em centavos para não haver erro de arredondamento.

| Produtos | Pedido de compra |
| --- | --- |
| ![Produtos](docs/screenshots/produtos.png) | ![Pedido](docs/screenshots/pedido.png) |

## Stack

**Backend** — Go 1.24, [chi](https://github.com/go-chi/chi) (roteamento), [pgx](https://github.com/jackc/pgx) (PostgreSQL), JWT, bcrypt, `log/slog` para logs estruturados, migrations SQL embutidas no binário.

**Frontend** — React 19, TypeScript, Vite, React Router, TanStack Query, React Hook Form + Zod, Tailwind CSS v4, Vitest + Testing Library.

**Infra** — Docker multi-stage (imagem final distroless, sem shell, usuário não-root), Docker Compose, Nginx, GitHub Actions.

## Rodando

Pré-requisito: Docker.

```bash
cp .env.example .env
docker compose up -d --build
docker compose run --rm --entrypoint /app/seed api   # dados de demonstração
```

Acesse **http://localhost:3000**. Contas criadas pelo seed (senha `lastro123`):

| E-mail | Perfil | Pode |
| --- | --- | --- |
| `estoque@lastro.dev` | Estoquista | Movimentar estoque, criar e receber pedidos |
| `gestor@lastro.dev` | Gestor | Tudo acima + aprovar compras, cadastros, auditoria |
| `admin@lastro.dev` | Administrador | Tudo acima + gerenciar usuários |

### Desenvolvimento local (com hot reload)

```bash
make setup     # go mod tidy + npm install
make dev-db    # só o Postgres no Docker
make api       # API em :8080 (aplica migrations ao iniciar)
make web       # interface em :5173, com proxy para a API
```

`make help` lista todos os comandos.

## Testes

```bash
make test      # go test -race ./... e vitest
make lint      # go vet, eslint e tsc
```

- **Domínio (Go):** máquina de estados do pedido, cálculo de saldo e ajuste, validação de CNPJ, normalização de entrada.
- **HTTP (Go):** login, rate limit, rotas protegidas por perfil, formato do erro de validação, CORS. Usa um `Store` falso, sem banco.
- **Frontend:** parsing de valores em real (`"1.234,50"` → `123450`), máscaras, schemas Zod e componentes.

O CI roda tudo isso a cada push e ainda constrói as imagens Docker.

## Arquitetura

```
backend/
  cmd/api            ponto de entrada: config, conexão, migrations, graceful shutdown
  cmd/seed           dados de demonstração
  internal/domain    regras de negócio puras, sem dependências externas
  internal/store     PostgreSQL (pgx), transações, auditoria
  internal/httpapi   rotas, middlewares, handlers
  internal/auth      JWT e senhas
frontend/src/
  features/          uma pasta por área: páginas, formulários, hooks de dados, schemas
  components/ui      componentes base (botão, campos, tabela, drawer)
  lib/               cliente HTTP, formatação pt-BR, helpers de formulário
```

Algumas decisões:

- **Regras no domínio, não no handler.** `domain.CheckTransition` decide se um pedido pode ir de um status a outro e com qual perfil; o handler só traduz o erro para HTTP. Isso deixa as regras testáveis sem banco nem servidor.
- **Interface do repositório declarada por quem consome.** O pacote `httpapi` define a interface `Store` de que precisa; o Postgres a implementa. Nos testes entra um fake.
- **Erros com campo.** A API responde `422` com `{"error": {"fields": {"sku": "já existe…"}}}` e o frontend coloca a mensagem embaixo do campo certo (`lib/forms.ts`).
- **Dinheiro em centavos (`int64`).** Nada de `float` para valores.
- **Sem framework de UI pronto.** Os componentes são pequenos e próprios, com acessibilidade básica: foco visível, `aria-invalid`, `<dialog>` nativo para os painéis laterais, link para pular ao conteúdo.

## API

Base: `/api/v1`. Todas as rotas, exceto login, exigem `Authorization: Bearer <token>`.

| Método | Rota | Perfil mínimo |
| --- | --- | --- |
| `POST` | `/auth/login` | público (10 tentativas/min por IP) |
| `GET` | `/auth/me`, `/dashboard` | estoquista |
| `GET` | `/products`, `/products/{id}`, `/products/{id}/movements`, `/products/categories`, `/products/export.csv` | estoquista |
| `POST` `PUT` | `/products`, `/products/{id}` | gestor |
| `GET` `POST` | `/movements` | estoquista |
| `GET` | `/suppliers`, `/suppliers/{id}` | estoquista |
| `POST` `PUT` | `/suppliers`, `/suppliers/{id}` | gestor |
| `GET` `POST` `PUT` | `/purchase-orders`, `/purchase-orders/{id}` | estoquista |
| `POST` | `/purchase-orders/{id}/{submit\|approve\|reject\|receive\|cancel}` | depende da etapa |
| `GET` | `/audit` | gestor |
| `GET` `POST` `PATCH` | `/users`, `/users/{id}` | administrador |

Health checks: `GET /healthz` (processo vivo) e `GET /readyz` (banco acessível).

## Próximos passos

- Recebimento parcial de pedidos
- Relatório de giro de estoque e curva ABC
- Notificação por e-mail quando um pedido aguarda aprovação
- Testes de integração do repositório com Testcontainers
