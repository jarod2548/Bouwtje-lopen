# Componentdiagram

De applicatie gebruikt een gelaagde structuur per resource. De HTTP-handlers vertalen requests naar domeinmodellen, services voeren validatie uit en repositories doen databasebewerkingen met GORM.

```mermaid
flowchart TB
    Client[HTTP-client]
    subgraph App[Go-applicatie]
        Main[cmd/Main.go\nserver, DB-verbinding, AutoMigrate]
        Mux[net/http ServeMux]
        subgraph Resources[Resourcecomponenten]
            UH[User handler] --> US[User service] --> UR[User PostgreSQL repository]
            PH[Project handler] --> PS[Project service] --> PR[Project PostgreSQL repository]
            WH[Woning handler] --> WS[Woning service] --> WR[Woning PostgreSQL repository]
            NH[Notitie handler] --> NS[Notitie service] --> NR[Notitie PostgreSQL repository]
        end
        Cloud[Cloudinary service]
        GORM[GORM PostgreSQL-driver]
        Main --> Mux
        Main --> GORM
        Main --> UH
        Main --> PH
        Main --> WH
        Main --> NH
        Mux --> UH
        Mux --> PH
        Mux --> WH
        Mux --> NH
        UR --> GORM
        PR --> GORM
        WR --> GORM
        NR --> GORM
        NS -. afbeeldingsupload .-> Cloud
    end
    DB[(PostgreSQL)]
    External[Cloudinary]
    Client --> Mux
    GORM --> DB
    Cloud -. API .-> External
```

**Aansluitstatus:** de notitie-serviceconstructor vereist zowel een repository als Cloudinary-service. De aanroep in `cmd/Main.go` geeft momenteel alleen de repository door, dus de applicatie compileert niet. De Cloudinary-koppeling in het diagram beschrijft de bedoelde architectuur.
