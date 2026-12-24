# Known issues

Gaps of the prototype, collected on 2026-12-24. Planned features are in `PLAN.md`.

## Not built yet

- Work report from a photo: recognition (mocked for now), transfer of the works to the client's garage, moving the next service date. `garage.RecordWork` is ready for it.
- Booking for a whole day (`PLAN.md`, section 10a).
- Search: Polish queries, nearest free time on the cards, search by symptom.
- Merging duplicate cards, history of card edits, address lookup on the map.
- Android does not follow the API changes. A garage entry may now have `odometer_km: null`, which breaks the current client.

## Known defects

- Switching online booking off does not keep the old hours; they have to be entered again.
- When the limit of invitation messages is reached, the owner is not told that no message was sent.
- A user who turned important SMS off and has no Telegram sees the decision on an appeal only on the site.
- New services get the city centre as an approximate location; search should hide the distance for them.
- `services_price_range_check` accepts an "exact" or "from" price without a value.
- Session refresh is shared in process memory, so web and admin work only as a single replica.
- The comment in `apps/web/components/providers.tsx` about slots writing to the database is outdated.
- `apps/api/internal/garage/stats_test.go` is not formatted with gofmt.

## Not checked

- In a browser after the redesign: claiming a card by a phone code, the owner's answer to an appeal, approval and refusal by an administrator, two people editing one card, completing a new booking, switching booking off, a night shift, the cabinet of a manager and of an employee.
- In a browser at all: the booking step of the setup checklist, confirmed requests in the "Записи" tab, the "Оставить заявку" button.
- Garage: attaching files, restoring deleted records, revoking a history link, saving the fuel, document and mileage forms.
- Notification settings: how the page looks while Telegram is being connected and after it is connected.
- Real SMS and Telegram delivery; only a local fake server was used.

## Demo data

- Never connect a real SMS gateway to a database with demo data: some numbers may belong to real people.
- There are no demo work orders, attached files or appeal documents.
- Two days after seeding, the open demo appeal triggers a reminder to its owner.
