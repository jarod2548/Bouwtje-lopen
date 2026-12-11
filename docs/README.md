# Bouwtje-lopen documentatie

Deze map beschrijft de huidige repository-implementatie.

- [Flowdiagram](flow-diagram.md) — request-flow door API, services en opslag.
- [Componentdiagram](component-diagram.md) — interne Go-componenten en hun relaties.
- [API-endpoints](api-endpoints.md) — beschikbare routes, bodies en responses.
- [Databaseontwerp](database-design.md) — tabellen, kolommen en constraints.
- [ERD](erd.md) — entiteiten en relaties.
- [Systeemdiagram](system-diagram.md) — deployment en externe afhankelijkheden.

## Lees dit eerst

De diagrammen en beschrijvingen zijn afgeleid van de code in `cmd/` en `internal/`. De huidige code heeft een compileerfout bij het opbouwen van de notitie-service: `cmd/Main.go` roept `notitie.NewService` aan met één argument, terwijl de constructor ook een Cloudinary-service vereist. Daardoor start de applicatie in de huidige toestand niet. De notitie-handler bevat bovendien geen `GET /notities`-route, hoewel de service en repository wel een algemene lijstfunctie hebben.
