
# 📚 ComicsInventory API

API em **Go** para gerenciamento de HQs/Livros, com autenticação via JWT, persistência em MySQL e deploy em **AWS Lambda + Function URL** usando **Terraform**.

---

## ⚙️ Funcionalidades

* Autenticação com API Key → gera token JWT (`POST /auth/token`)
* Rotas protegidas por **Bearer Token**
* CRUD de `items` (HQs/Livros) com paginação (`/items`)
* Respostas JSON padronizadas
* Deploy serverless em AWS Lambda (runtime Go custom)
* Infraestrutura como código com Terraform (S3 para artefatos + Lambda Function URL)

---

## 📂 Estrutura

```
comicsinventory-be/
├─ cmd/lambda/main.go     # entrypoint para Lambda
├─ router/                # router HTTP custom
├─ repo/                  # repositório SQL
├─ service/               # regras de negócio
├─ controllers/           # controllers HTTP
├─ response/              # helper de resposta JSON
├─ terraform/             # IaC Terraform (S3, Lambda, IAM, Function URL)
├─ Makefile               # build/zip
└─ dist/                  # artefatos gerados (bootstrap, function.zip)
```

---

## 🚀 Como rodar localmente

Pré-requisitos:

* Go 1.21+
* MySQL/MariaDB rodando
* Variáveis de ambiente (`.env` ou exportadas)

```bash
export API_KEY=segredo
export JWT_SECRET=segredo
export JWT_ISSUER=segredo
export JWT_TTL=1800

export DB_HOST=localhost
export DB_PORT=2222
export DB_USER=user
export DB_PASS=pass
export DB_NAME=dbname
export DB_TLS=false
```

Rodar:

```bash
go run main.go
```

Testar:

```bash
curl -i http://localhost:8080/health
```

---

## 🛠️ Build para AWS Lambda

Lambda exige binário Linux/amd64 chamado `bootstrap`.

```bash
make zip
# gera dist/bootstrap e dist/function.zip
```

---

## ☁️ Deploy na AWS

Pré-requisitos:

* AWS CLI configurado (`aws configure`)
* Terraform 1.6+

### Primeira vez

```bash
cd terraform
terraform init
terraform apply \
  -var="region=sa-east-1" \
  -var="api_key=secret" \
  -var="jwt_secret=segredo" \
  -var="jwt_issuer=secret" \
  -var="db_host=secret" \
  -var="db_user=secret" \
  -var="db_pass=senha" \
  -var="db_name=secret" \
  -var="db_tls=skip-verify"
```

Saída esperada:

```
function_url = "https://xxxx.lambda-url.sa-east-1.on.aws/"
```

---

## 🔄 Atualizando a Lambda

Sempre que mudar o código:

```bash
# rebuild zip
make zip

# aplicar terraform (vai detectar novo hash e publicar)
cd terraform
terraform apply \
  -var="region=sa-east-1" \
  -var="api_key=..." \
  -var="jwt_secret=..." \
  -var="jwt_issuer=..." \
  -var="db_host=..." \
  -var="db_user=..." \
  -var="db_pass=..." \
  -var="db_name=..." \
  -var="db_tls=skip-verify"
```

---

## 📡 Rotas principais

### Healthcheck

```bash
GET /health
```

### Obter token

```bash
POST /auth/token
{ "api_key": "secret" }
```

### Listar items

```bash
GET /items
Authorization: Bearer <token>
```

---

## 📝 Notas

* Para ambiente de produção, configure `DB_TLS=required` com CA válida do provedor.
* Function URL já inclui CORS liberado para `*`, ajuste se quiser restringir.
* Para logs: use CloudWatch (`/aws/lambda/<function_name>`).

---