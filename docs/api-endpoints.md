# API-endpoints

De API gebruikt JSON en de standaard Go `net/http`-router. De server luistert standaard op poort `8080`; stel `PORT` in om dit te wijzigen. Er is geen authenticatie- of autorisatielaag zichtbaar in de huidige code. Iedere JSON-body is maximaal 1 MiB, moet één JSON-waarde bevatten en mag geen onbekende velden bevatten.

## Routes

| Methode | Pad | Beschrijving | Successtatus |
|---|---|---|---|
| `POST` | `/users` | Gebruiker aanmaken | `201 Created` |
| `GET` | `/users` | Alle gebruikers ophalen | `200 OK` |
| `GET` | `/users/{id}` | Gebruiker ophalen | `200 OK` |
| `PUT` | `/users/{id}` | Gebruiker volledig bijwerken | `200 OK` |
| `DELETE` | `/users/{id}` | Gebruiker verwijderen | `204 No Content` |
| `POST` | `/projects` | Project aanmaken | `201 Created` |
| `GET` | `/projects` | Alle projecten ophalen | `200 OK` |
| `GET` | `/projects/{id}` | Project ophalen | `200 OK` |
| `PUT` | `/projects/{id}` | Project volledig bijwerken | `200 OK` |
| `DELETE` | `/projects/{id}` | Project verwijderen | `204 No Content` |
| `POST` | `/woningen` | Woning aanmaken | `201 Created` |
| `GET` | `/woningen` | Alle woningen ophalen | `200 OK` |
| `GET` | `/woningen/{id}` | Woning ophalen | `200 OK` |
| `GET` | `/woningen/project/{projectID}` | Woningen van een project ophalen | `200 OK` |
| `PUT` | `/woningen/{id}` | Woning volledig bijwerken | `200 OK` |
| `DELETE` | `/woningen/{id}` | Woning verwijderen | `204 No Content` |
| `POST` | `/notities` | Notitie aanmaken | `201 Created` |
| `GET` | `/notities/{id}` | Notitie ophalen | `200 OK` |
| `GET` | `/notities/woningen/{woningid}` | Notities van een woning ophalen | `200 OK` |
| `PUT` | `/notities/{id}` | Notitie volledig bijwerken | `200 OK` |
| `DELETE` | `/notities/{id}` | Notitie verwijderen | `204 No Content` |

Een succesvolle `POST` retourneert een `Location`-header met het nieuwe resourcepad. Er is **geen** geregistreerde `GET /notities`-route; de lijst is alleen per woning opvraagbaar.

## JSON-velden

### Gebruiker

`POST /users` en `PUT /users/{id}` verwachten:

```json
{"name":"Ada Lovelace","email":"ada@example.com"}
```

Response bevat `id`, `name` en `email`. `name` en `email` mogen na trimmen niet leeg zijn. `email` is uniek. Hoewel `id` ook als DTO-veld bestaat, genereert de repository een UUID wanneer die ontbreekt.

### Project

`POST /projects` en `PUT /projects/{id}` verwachten:

```json
{"name":"Renovatie"}
```

`name` mag niet leeg zijn. Response bevat `id` en `name`.

### Woning

`POST /woningen` en `PUT /woningen/{id}` verwachten:

```json
{"naam":"Woning 1","adres":"Dorpsstraat 1","type":"HUIS","project_id":"00000000-0000-0000-0000-000000000000"}
```

Vervang de voorbeeld-UUID door een bestaande project-ID. `naam`, `adres`, `type` en `project_id` zijn vereist door de servicelaag. De bedoelde woningtypen zijn `APPARTEMENT` en `HUIS`; de huidige service controleert alleen dat `type` niet leeg is. Response bevat `id`, `naam`, `adres`, `type`, `project_id` en `hasLogbook` (momenteel altijd `false`).

### Notitie

`POST /notities` verwacht:

```json
{"woning_id":"00000000-0000-0000-0000-000000000000","titel":"Dak controleren","tekst":"Controleer op lekkage.","urgentie":"HOOG","foto_base64":""}
```

`woning_id`, `titel` en `tekst` zijn vereist; de woning moet bestaan. Beoogde urgentiewaarden zijn `GEEN`, `LAAG`, `MIDDEL` en `HOOG`. `foto_base64` is optioneel; de bedoelde implementatie uploadt deze afbeelding naar Cloudinary. Response bevat `id`, `woning_id`, `titel`, `tekst` en `urgentie` (geen foto-URL).

`PUT /notities/{id}` gebruikt dezelfde JSON-structuur, maar foto-upload is uitsluitend bedoeld voor aanmaken en wordt niet uitgevoerd tijdens update.

## Fouten

Fouten hebben doorgaans de vorm `{"error":"..."}`. De gebruikte statussen zijn:

- `400 Bad Request`: ongeldige UUID, JSON-body of domeinvelden.
- `404 Not Found`: resource bestaat niet; voor notities ook wanneer de gekoppelde woning niet bestaat.
- `409 Conflict`: e-mailadres van een gebruiker is al in gebruik.
- `500 Internal Server Error`: overige fouten; de response bevat de generieke melding `internal server error`.

Een succesvolle delete retourneert geen JSON-body (`204`). Een succesvolle lege lijst wordt als `[]` geretourneerd.

## Implementatiestatus

De huidige repository compileert niet doordat `cmd/Main.go` de vereiste Cloudinary-parameter niet doorgeeft aan `notitie.NewService`. De notitie-routes kunnen daardoor niet in een draaiende server worden getest totdat die wiring is hersteld.
