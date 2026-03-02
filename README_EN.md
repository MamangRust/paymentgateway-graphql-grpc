# Payment Gateway (GraphQL & gRPC)

This project is a payment gateway system that provides two API interfaces: GraphQL and gRPC. The system is built using Go and follows Clean Architecture principles to separate application layers.

## Key Features

- **Dual API:** Provides GraphQL endpoints for query flexibility and gRPC for high-performance inter-service communication.
- **Authentication & Authorization:** Uses JWT to secure endpoints and role-based access control to manage permissions.
- **User Management:** Registration, login, and user profile management.
- **Financial Features:** Card management, balance management, top-up, transfers, withdrawals, and transaction history.
- **Database:** Uses PostgreSQL as the primary database.

---

## Architecture Overview

This project adopts a Layered Architecture approach inspired by Clean Architecture. It separates concerns into clear layers: `Handler`, `Service`, `Repository`, and `Domain`.

- **Handlers (gRPC & GraphQL):** The outermost layer that receives requests from clients. This layer is responsible for input validation, calling the appropriate services, and formatting responses.
- **Services:** Contains the core business logic of the application. Services orchestrate data from various repositories and perform complex operations.
- **Repositories:** The data access layer responsible for communicating with the database. This abstracts database queries from the business logic layer.
- **Domain/Model:** Represents core entities and value objects of the system.

```mermaid
graph TD
    subgraph Client
        A[User / Client App]
    end

    subgraph API Gateway
        B[GraphQL API Gateway]
    end

    subgraph Application Core
        C[gRPC API Server]
        D[Middlewares Auth, Rate Limit, etc]
        E[Handlers gRPC & GraphQL Resolvers]
        F[Services Business Logic]
        G[Repositories Data Access Layer]
    end

    subgraph Infrastructure
        H[PostgreSQL Database]
        I[Proto & GraphQL Schema]
    end

    A --> B
    B -->|Resolver calls via gRPC| C
    C --> D
    D --> E
    E --> F
    F --> G
    G --> H
    E -- Uses contracts from --> I

```

---

## Entity Relationship Diagram (ERD)

The following diagram represents the relationships between main entities in the database.

```mermaid
erDiagram
    USER {
        string id PK
        string name
        string email
        string password
        datetime created_at
        datetime updated_at
    }

    ROLE {
        int id PK
        string name
    }

    USER_ROLE {
        string user_id PK, FK
        int role_id PK, FK
    }

    MERCHANT {
        string id PK
        string user_id FK
        string name
    }

    CARD {
        string id PK
        string user_id FK
        string card_number
        string cvv
        string expired
    }

    SALDO {
        string id PK
        string user_id FK
        float balance
    }

    TRANSACTION {
        string id PK
        string card_id FK
        string merchant_id FK
        float amount
        string description
        datetime transaction_date
    }

    TOPUP {
        string id PK
        string user_id FK
        string saldo_id FK
        float amount
        string method
    }

    WITHDRAW {
        string id PK
        string user_id FK
        string saldo_id FK
        float amount
    }

    TRANSFER {
        string id PK
        string from_user_id FK
        string to_user_id FK
        float amount
    }

    REFRESH_TOKEN {
        string id PK
        string user_id FK
        string token
        datetime expired_at
    }

    USER ||--|{ USER_ROLE : "has"
    ROLE ||--|{ USER_ROLE : "has"
    USER ||--|{ MERCHANT : "owns"
    USER ||--o{ CARD : "has"
    USER ||--|| SALDO : "has"
    USER ||--o{ TOPUP : "performs"
    USER ||--o{ WITHDRAW : "performs"
    USER ||--o{ REFRESH_TOKEN : "has"
    SALDO ||--o{ TOPUP : "target of"
    SALDO ||--o{ WITHDRAW : "source of"
    CARD ||--o{ TRANSACTION : "used in"
    MERCHANT ||--o{ TRANSACTION : "receives"
    USER }o--o{ TRANSFER : "sends"
    USER }o--o{ TRANSFER : "receives"

```

---

## Usage Guide

### Prerequisites

- [Go](https://golang.org/doc/install) (version 1.18 or higher)
- [Docker](https://www.docker.com/get-started) and Docker Compose
- [Make](https://www.gnu.org/software/make/)
- [protoc](https://grpc.io/docs/protoc-installation/)

### Installation & Setup

1.  **Clone Repository**

    ```bash
    git clone https://github.com/MamangRust/paymentgateway-graphql-grpc.git
    cd paymentgateway-graphql-grpc
    ```

2.  **Environment Configuration**
    Create an `.env` file in the root directory of the project by copying from the example.

        ```bash
        cp .env.example .env
        ```

        Adjust the variables in the `.env` file according to your local configuration.

        **Example `.env`:**

        ```env
        # Postgres
        DB_DRIVER=postgres

        DB_HOST=postgres
        DB_HOST=localhost
        DB_PORT=5432
        DB_USERNAME=postgres
        DB_PASSWORD=postgres
        DB_NAME=ecommerce_grpc

        DB_MAX_OPEN_CONNS=50
        DB_MAX_IDLE_CONNS=10
        DB_CONN_MAX_LIFETIME=30m

        DB_SEEDER=false

        SECRET_KEY=yantopedia

        DB_URL=postgres://postgres:postgres@localhost:5432/ecommerce_grpc
        ```

    Otherwise, ensure you have a PostgreSQL instance running and its configuration matches the `.env` file.

3.  **Install Dependencies**

    ```bash
    go mod tidy
    ```

4.  **Generate Code from Proto**
    Whenever you modify `.proto` files, run this command to update the generated Go code.

    ```bash
    make generate-proto
    ```

5.  **Run Database Migrations**
    This command will create all required tables in your database.

    ```bash
    make migrate
    ```

6.  **Run Server**
    ```bash
    go run cmd/server/main.go
    ```
    The server will now be running at:
    - **gRPC Server:** `localhost:50051`
    - **GraphQL Server:** `http://localhost:8080/query`

### Makefile Commands

- `make migrate`: Run database migrations to the latest version.
- `make migrate-down`: Revert the last database migration.
- `make generate-proto`: Generate Go code from protobuf files.
