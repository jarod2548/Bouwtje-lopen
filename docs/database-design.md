# Databaseontwerp

De applicatie gebruikt PostgreSQL via GORM. Bij startup opent `cmd/Main.go` de verbinding met `DATABASE_URL` en maakt of wijzigt de tabellen met `AutoMigrate`. Er zijn geen aparte migratiebestanden in de repository. Docker Compose levert de PostgreSQL-container en de persistente volume `postgres_data`.

## Tabellen

### `users`

| Kolom | Type / constraints | Betekenis |
|---|---|---|
| `id` | UUID, primary key | Gebruikers-ID; door repository gegenereerd als niet meegegeven |
| `name` | string, NOT NULL | Naam |
| `email` | string, NOT NULL, unique index | Uniek e-mailadres |

Gebruikers zijn in het huidige model niet gekoppeld aan projecten of woningen.

### `projects`

| Kolom | Type / constraints | Betekenis |
|---|---|---|
| `id` | UUID, primary key | Project-ID; door repository gegenereerd |
| `name` | string, NOT NULL | Projectnaam |

### `woningen`

| Kolom | Type / constraints | Betekenis |
|---|---|---|
| `id` | UUID, primary key | Woning-ID; door repository gegenereerd |
| `name` | string, NOT NULL | Naam van de woning (API-veld `naam`) |
| `address` | string, NOT NULL | Adres (API-veld `adres`) |
| `type` | string, NOT NULL | Woningtype; bedoeld: `APPARTEMENT` of `HUIS` |
| `has_logbook` | boolean, NOT NULL, default `false` | Logboek-indicator |
| `project_id` | UUID, NOT NULL, foreign key naar `projects.id` | Bijbehorend project |

De tabelstructuur bevat `has_logbook`, maar het domeinmodel en de repository-DTO-mapping laten die waarde niet door; de API-response geeft momenteel altijd `false` terug.

### `notities`

| Kolom | Type / constraints | Betekenis |
|---|---|---|
| `id` | UUID, primary key | Notitie-ID; door repository gegenereerd |
| `woning_id` | UUID, NOT NULL, geïndexeerd, foreign key naar `woningen.id` | Bijbehorende woning |
| `titel` | string, NOT NULL | Titel |
| `tekst` | string, NOT NULL | Notitietekst |
| `urgentie` | string, NOT NULL | Bedoeld: `GEEN`, `LAAG`, `MIDDEL` of `HOOG` |
| `foto_url` | nullable string volgens het DBO-model | URL van een externe afbeelding, indien beschikbaar |

De huidige code laat geen database-constraints zien die `type` of `urgentie` beperken tot de genoemde waarden; de services controleren alleen dat woningtype niet leeg is. Er zijn geen timestamps of expliciete cascade-regels gedefinieerd. Verwijderen van een project of woning met afhankelijke records kan daarom door de foreign keys worden geweigerd.

## Relaties en indices

- `projects` 1 — N `woningen` via `woningen.project_id`.
- `woningen` 1 — N `notities` via `notities.woning_id`.
- `users` heeft geen foreign-keyrelaties.
- `users.email` heeft een unieke index; `notities.woning_id` heeft een index. De foreign keys worden door GORM op basis van de DBO-associaties gemigreerd.

## Configuratie

Docker Compose bouwt de app en koppelt `DATABASE_URL` aan PostgreSQL-service `database`. De databasegegevens komen uit `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` en `POSTGRES_IMAGE`; de HTTP-poort komt uit `APP_PORT`/`PORT`. Zie `.env.example` voor voorbeeldwaarden. Gebruik een eigen sterk wachtwoord buiten lokale ontwikkeling.
