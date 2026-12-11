# Entity Relationship Diagram (ERD)

Het ERD volgt de GORM DBO's. `users` is momenteel een zelfstandige entiteit.

```mermaid
erDiagram
    PROJECTS ||--o{ WONINGEN : bevat
    WONINGEN ||--o{ NOTITIES : heeft

    USERS {
        uuid id PK
        string name
        string email UK
    }

    PROJECTS {
        uuid id PK
        string name
    }

    WONINGEN {
        uuid id PK
        string name
        string address
        string type
        boolean has_logbook
        uuid project_id FK
    }

    NOTITIES {
        uuid id PK
        uuid woning_id FK
        string titel
        string tekst
        string urgentie
        string foto_url
    }
```

- Een project kan nul of meer woningen bevatten; iedere woning verwijst naar één project.
- Een woning kan nul of meer notities hebben; iedere notitie verwijst naar één woning.
- `users.email` is uniek. Er bestaat geen relatie tussen gebruikers en de overige tabellen.
