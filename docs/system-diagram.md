# Systeemdiagram

Het diagram toont de Docker Compose-configuratie en de externe systemen zoals ze in de repository zijn beschreven.

```mermaid
flowchart LR
    User[Gebruiker / API-client]
    subgraph Compose[Docker Compose]
        App[Go API-container\nHTTP :APP_PORT]
        PG[(PostgreSQL-container\n:5432)]
        Vol[(postgres_data volume)]
        App -->|DATABASE_URL| PG
        PG --- Vol
    end
    User -->|HTTP/JSON| App
    App -. bedoelde foto-upload .-> Cloud[Cloudinary]
```

## Runtimeconfiguratie

- De API luistert op `PORT` (Compose geeft `APP_PORT` door; standaard in de Go-app `8080`).
- PostgreSQL gebruikt `POSTGRES_IMAGE`, `POSTGRES_USER`, `POSTGRES_PASSWORD` en `POSTGRES_DB`.
- De database heeft een healthcheck; de app start nadat die gezond is.
- `postgres_data` bewaart databasebestanden buiten de levensduur van de container.
- De notitie-service bevat code voor Cloudinary-upload en verwacht `CLOUDINARY_URL`, maar de huidige Compose-configuratie definieert die variabele niet en de service is niet correct vanuit `cmd/Main.go` geïnitialiseerd. Het diagram toont deze verbinding daarom als bedoeld, niet als werkend onderdeel.
