# SovereignID

**SovereignID** is a self-hosted, lightweight Identity Provider (IdP) written in Go.  
It implements basic **OpenID Connect (OIDC)** and **OAuth2** flows, allowing you to manage users, roles, and authentication without relying on external SaaS providers.

---

## 🚀 Getting Started

### Requirements
- [Docker](https://www.docker.com/get-started)
- [Docker Compose](https://docs.docker.com/compose/install/)

(Optional for development outside Docker):
- [Go 1.22+](https://go.dev/dl/)
- MySQL 8.0+

---

### 🐳 Running with Docker Compose

#### Start
```bash
docker-compose up --build
```
#### Stop
```
docker-compose down
```
... and remove data
```
docker-compose down -v
``` 

---------------------------
# SovereignID

## Overview  (WIP)
SovereignID is a self-hosted, web-based identity and user management system. It allows administrators to define custom roles and permissions, while giving users a straightforward interface to manage their personal details, credentials, password updates, and reminders. The goal is to provide a lightweight, flexible alternative to external authentication services, with full control remaining in your hands.  

## Requirements  
- Open-source project with all code available in a single repository.  
- Minimal dependencies beyond core language, database, and modern browser requirements.  
- Technology stack: Go for backend development, JavaScript for client-side interaction, and support for either MySQL or MSSQL as the database layer.  
