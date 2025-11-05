# TesteAiqfome API

Este é o repositório do API TesteAiqfome, uma API de favoritos de clientes.

## Pré-requisitos

Antes de começar, certifique-se de ter instalado:

- [Go](https://golang.org/dl/)
- [Docker](https://www.docker.com/get-started)
- [Git](https://git-scm.com/install)

## Configuração

### 1. Clone o repositório

```bash
git clone https://github.com/ronaldalds/testeaiqfome.git
```

### 2. Acesse o diretório do projeto

```bash
cd testeaiqfome
```

### 3. Configure as variáveis de ambiente

```env
APP_NAME='api'
APP_VERSION='v0.1.0'
APP_TIMEZONE='America/Fortaleza'
APP_PORT=5544

DB_HOST='psql'
DB_PORT=5432
DB_USER='aiqfome'
DB_PASSWORD='test'
DB_DATABASE='test'
DB_SCHEMA='public'

URL_FAKESTORE='https://fakestoreapi.com/products'

COLLECTOR_OPENTELEMETRY='http://localhost:4317'

JWT_SECRET='string'
JWT_EXPIRE_ACCESS=3600
```

## Executando

### 1. Executando com Docker Compose

```bash
docker compose up -d --build
```


### 2. Parar e remover containers e volumes
Para parar os serviços:
```bash
docker compose down
```

Se quiser remover volumes e imagens:
```bash
docker compose down --volumes --rmi all
```

## Uso

### 1. A API estará disponível
http://localhost:5544/api/v1

### 1. O Swagger da API estará disponível
http://localhost:5544/swagger

## Endpoints Disponíveis
### Health check
| Método | Endpoint                   | Descrição                     |
|--------|----------------------------|-------------------------------|
| `GET`  |`/api/v1/health`            | Faz um health check           |

### Autenticação
| Método | Endpoint                   | Descrição                     |
|--------|----------------------------|-------------------------------|
| `POST` |`/api/v1/auth/login`        | Login do cliente              |
| `POST` |`/api/v1/auth/register`     | Registrar cliente             |

### Como a autenticação funciona
- **Login:**
  - Usuário envia credenciais para `/api/v1/auth/login`
  - Serviço valida e retorna:
    - `access_token`

- **Acesso a endpoints de clientes:**
  - Incluir header: `Authorization: <access_token>`

### Clientes
| Método    | Endpoint                  | Descrição                     |
|-----------|---------------------------|-------------------------------|
| `GET`     | `/api/v1/clients`         | Visualizar lista de clientes  |
| `GET`     | `/api/v1/clients/{id}`    | Visualizar cliente específico |
| `PUT`     | `/api/v1/clients/{id}`    | Editar cliente                |
| `DELETE`  | `/api/v1/clients/{id}`    | Deletar cliente               |