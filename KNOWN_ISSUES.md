# Known issues

Gaps of the prototype, updated on 2026-12-29. Planned features are in `PLAN.md`.

## Not built yet

- Real recognition of work sheets. Development and test use a mock with invented data; elsewhere the endpoint answers 503.
- Cleanup of photo files that no longer belong to a report.
- Search: Polish queries, symptoms in the suggestions.
- Merging duplicate cards, history of card edits, address lookup on the map.
- Android does not follow the API changes. A garage entry may now have `odometer_km: null`, which breaks the current client.

## Known defects

- A user who turned important SMS off and has no Telegram sees the decision on an appeal only on the site.
- Near a chosen place a service with sooner free time may still stand above a closer one; sorting by distance fixes the order.
- A link to a work report cannot be revoked; it expires after 90 days.
- Search ranks by free time only within one page: a service free today does not move up from a later page.
- Session refresh is shared in process memory, so web and admin work only as a single replica.

## Not checked

- In a browser after the redesign: claiming a card by a phone code, the owner's answer to an appeal, approval and refusal by an administrator, two people editing one card, a night shift, access management by a manager and an employee.
- In a browser at all: the booking step of the setup checklist, confirmed requests in the "Записи" tab, the "Оставить заявку" button.
- Work reports: correcting a sent report, a report without a booking.
- Day booking: moving a booking to another day.
- Garage: attaching files, restoring deleted records, revoking a history link, saving the fuel, document and mileage forms.
- Notification settings: how the page looks while Telegram is being connected and after it is connected, for a service and for a driver.
- Several posts: changing their number in a browser. The API is covered by tests.
- The Yandex map: there is no key, so only OpenStreetMap was checked.
- Real SMS and Telegram delivery; only a local fake server was used.

## Demo data

- Never connect a real SMS gateway to a database with demo data: some numbers may belong to real people.
- There are no demo attached files, report photos or appeal documents.
- Two days after seeding, the open demo appeal triggers a reminder to its owner.
