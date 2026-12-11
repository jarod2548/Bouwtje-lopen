# Flowdiagram

Onderstaand diagram toont de algemene afhandeling van een HTTP-aanvraag. De concrete route bepaalt welke handler en service worden gebruikt.

```mermaid
flowchart TD
    C[HTTP-client] --> M[net/http ServeMux]
    M --> H[Resource handler]
    H --> V{ID en JSON geldig?}
    V -- Nee --> E400[400 JSON-fout]
    V -- Ja --> S[Resource service]
    S --> B{Domeinvalidatie geslaagd?}
    B -- Nee --> E4xx[400 of 404/409]
    B -- Ja --> R[PostgreSQL repository]
    R --> G[GORM]
    G --> DB[(PostgreSQL)]
    DB --> G
    G --> R
    R --> S
    S --> H
    H --> O[JSON-response of 204]
```

## Notitie aanmaken met foto

Een notitie-request kan `foto_base64` bevatten. De notitie-service is ontworpen om de afbeelding naar Cloudinary te uploaden en de URL bij de notitie op te slaan. Deze integratie is momenteel niet compleet aangesloten: de service-constructor vraagt om een Cloudinary-service, maar `cmd/Main.go` levert die niet aan. De huidige applicatie compileert daarom niet; dit deel is de bedoelde flow, niet een werkende runtime-flow.

```mermaid
flowchart LR
    C[Client: POST /notities] --> H[Notitie-handler]
    H --> S[Notitie-service]
    S -->|foto_base64 aanwezig| U[Base64 decoderen]
    U --> CL[Cloudinary upload]
    CL --> URL[foto_url]
    S --> R[Notitie-repository]
    URL -. opgenomen in notitie .-> R
    R --> DB[(PostgreSQL)]
    R --> H
    H --> C
```
