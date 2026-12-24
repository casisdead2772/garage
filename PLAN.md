# Garage: product and usability plan

Written 2026-12-24 from the code, a running local stack and the owner's requirements. Nothing here is implemented unless it is listed under "Already in place". Screen names are quoted in Russian because the interface is in Russian.

## 1. The core loop

Everything below serves one loop. A feature that does not shorten it can wait.

1. **Find.** The driver types what is wrong or needed, for example "замена масла bmw", and sees suitable services with a price and the nearest free time.
2. **Book.** The car, name and phone are already filled in. Two taps: choose a time, confirm.
3. **Notify.** The service receives the booking in Telegram, SMS or the app and can accept or move it from there.
4. **Report.** The mechanic photographs the work sheet, checks the recognised lines and the price, and sends it.
5. **Remember.** The visit appears in the driver's garage. The oil reminder moves forward by its own interval, for example 7,000 km.
6. **Return.** The reminder comes due and its button opens search or the same service with everything filled in. Back to step 2.

## 2. Decisions

Made by the owner:

- A service gets into the cabinet in one of two ways: **create a new one** or **claim an existing card**.
- A new service needs no verification at this stage (see the TODO in section 4).
- A card is claimed with a code sent to any phone number listed on it. It can be claimed this way once; the first person becomes the owner and grants access to others.
- Someone without access to the number sends an appeal through the site with documents.
- Booking has an optional select of a garage car. What it fills in stays editable.
- The garage has optional selects of makes and types of work; free text stays possible.
- AI recognition of work sheets is mocked for now.
- Search works without the Polish language for now: no Polish aliases or names of works. Polish letters in service names and addresses are still matched without accents. Polish aliases in section 6 are for a later step.
- The map is out of scope for now.
- Booking time is closed by default. The service opens it by saving its booking hours; opening hours are only a suggestion. A service without an active member accepts no online booking.
- Until the first production release, migrations contain no `ALTER`: a schema change edits the `CREATE TABLE` in place and databases are recreated and seeded with `make seed`.

Proposed defaults, used below unless changed:

- An appeal never removes the current owner automatically; an administrator decides.
- The driver confirms a service report before it changes the garage. After the first confirmation they can choose to trust that service.
- Only the owner manages access. Managers edit the card, offers, bookings and reports. Staff see bookings and send reports.

## 3. Already in place

| Area | State |
|---|---|
| Booking | Select of a garage car exists, the first car is preselected, name and phone are filled in. The booking stores only a text description, not the car itself. |
| Garage | Cars, work and fuel records, costs, reminders by date or mileage. A new record can be linked to a reminder and move it. |
| Claims | An application with a comment, approved by hand in the admin panel. No code is sent. |
| Creating a service | Only an administrator can do it (`POST /api/v1/admin/service-points`). |
| Access roles | `owner`, `manager` and `staff` exist in the database. There is no screen or endpoint to manage them. |
| Work reports | Tables `work_orders`, `work_order_items`, `work_order_documents` and `visits` exist. No code uses them. |
| Notifications | Table `outbox_events` exists. Nothing writes to it or sends from it. |
| Reference data | Migration 000013 loads the makes and works with aliases; `make seed` loads demo services, accounts, garage and bookings. |

## 4. Connecting a service

### Why it is unclear today

"Для бизнеса" and "Кабинет сервиса" are two menu items. The empty cabinet links to "Для бизнеса", which sends the person to the catalog, where the claim link is at the bottom of the service card. There is no way to add a service that is not in the catalog.

### Target flow

One entry, **"Подключить сервис"**, available from the empty cabinet, "Для бизнеса" and the footer. It opens `/cabinet/connect`:

1. **"Как называется ваш сервис?"** One field that searches by name, phone and address as the person types.
2. The results show name, address and masked phone. Each has **"Это мой сервис"**. Below them there is always **"Моего сервиса здесь нет — создать новый"**.

**Path A, claim an existing card**

1. Choose a number from the card. It is shown masked, for example `+48 •• ••• •• 01`. The person never types the destination number.
2. Enter the code. On success the cabinet opens on this card at once, with no waiting.
3. If the card already has an owner, or the number is not accessible, offer **"Нет доступа к номеру"**, which opens an appeal.

**Path B, create a new service**

1. Name, category, address, phone. Four fields, one screen.
2. Before saving, look for duplicates by normalized phone and by similar name nearby. If found: "Похоже, этот сервис уже есть" with a switch to path A.
3. The service is created, the person becomes its owner, and the cabinet opens with a checklist.

> TODO (verification, deliberately postponed): new services are published without checks. Before public launch add phone confirmation for the new card, a limit on services per account, and a moderation queue. Until then mark such cards as unverified.

**Appeals**

- Form: who you are, comment, documents (photo or PDF). Statuses: sent, under review, approved, declined with a reason. The applicant sees the status in the cabinet.
- The current owner is notified and gets time to answer. Google gives a current profile owner [three days](https://support.google.com/business/answer/4566671?hl=en); start with the same.
- The administrator sees both sides, the documents and the card history, then transfers ownership or declines. Documents are private, visible only to administrators, and deleted after a set period.

### Backend work

- `service_point_phones`: several numbers per card, with label and source. Today a card has one phone.
- Endpoints: search for claimable cards, send code, verify code, create a service, manage members, create and decide an appeal.
- Claim in one transaction: lock the point, check that it has no owner, create an approved claim, an `owner` membership and set `claimed`. The database already refuses `claimed` without an approved claim and an active owner.
- Migration: an approved claim currently requires a reviewer. Allow an empty reviewer for the automatic phone method.
- Limits on codes per card, per number, per account and per IP address. A code is bound to the card and the account that asked for it.
- Landlines cannot receive SMS: offer a voice call later, an appeal for now.

**Risk:** there is no SMS sending yet and the development code is the same for everyone, so until section 9 is done anyone could claim any card. Phone claims must stay off when `environment: production` until real sending works.

## 5. Every screen

Rules for all of them: one main action per screen; an empty screen says what to do next and has a button for it; a form asks only for what is needed now; a mistake explains how to fix it; the result of an action is visible immediately.

### Navigation

Today everyone sees five items, including both business ones. Proposed:

- Driver: **Поиск**, **Гараж**, **Записи**, profile menu.
- Profile menu: account, notifications, "Мои сервисы" or "Подключить сервис", sign out.
- Inside the cabinet, a separate menu: **Сегодня**, **Записи**, **Карточка**, **Услуги и цены**, **График**, **Доступ**.
- On phones: a bottom bar with the three driver items.
- Move `/local/bookings` to `/bookings` for drivers and `/cabinet/bookings` for services. The two audiences should not share a page.

### Поиск

- Above the field: the selected garage car ("Для BMW 320, 2016") with a cross to remove it. It raises services that work with the make; it does not hide the others.
- Popular works as buttons under the field, and due garage reminders first: "Пора заменить масло".
- Card: name, matched work with price, distance, open or closed, nearest free time, "Записаться".
- No results: say which condition to remove and offer a button that removes it.

### Карточка сервиса

- First screen: what they do, open until when, address, price from, "Записаться". On phones the button stays at the bottom.
- Each offer has its own "Записаться" that carries the offer into booking.
- "Вы были здесь 12 марта: замена масла" for a returning customer.
- "Это ваш сервис?" stays, but leads to the new claim flow and is hidden when the card has an owner.

### Запись

- One page: work, time, car, contacts. Everything known is filled in, so a returning customer only chooses a time and confirms.
- Car: optional select from the garage, plus "Другой автомобиль" and "Не указывать". **Selecting a car fills in the car and plate fields, and both stay editable.** Editing them changes this booking only, not the garage.
- Send `garage_vehicle_id` when a car was selected, otherwise the report cannot get back to the garage. Add a separate `vehicle_plate`.
- No car yet: after booking, offer "Сохранить машину в гараж" with one tap.
- After booking: address, route, add to calendar, move, cancel.

### Мои записи

- "Предстоящие" and "Прошедшие". The nearest one is large, with route, call, move and cancel.
- A proposed new time is a clear question: "Сервис предлагает 15:00" with "Согласиться" and "Другое время". Today it cannot be accepted.
- Past visit: work list, price, "Повторить", and a review later.

### Кабинет сервиса

- **Сегодня** is the start page: new requests that need an answer, today's cars in order of time, "Завершить визит".
- Checklist until complete: photo, hours, three offers with prices, notifications connected. Each line opens the right form.
- Hours, offers and card details become separate pages instead of one long one.
- **Доступ**: invite by phone number, choose a role, remove access. The last owner cannot be removed.

### Вход

- Return to the exact place, with everything entered kept.
- Ask to sign in at the last step of booking, not at the start.

### Админка

- One queue "Требует решения": appeals, tags, later new services.
- **Full editing of any card**, with or without an owner: names, contacts, address, coordinates, time zone, hours, photo, tags, offers, booking mode, verification, visible or hidden. Today an administrator cannot set tags directly, change the address or coordinates, or hide a closed service.
- Tags set by an administrator need no request and are verified at once.
- Merge duplicates: needed as soon as anyone can create a service.

## 6. Search as the main feature

### What was checked

39 queries against the 24 mock services. Before the reference seed was loaded:

| Query | Found | Problem |
|---|---|---|
| `замена масла`, `масло`, `поменять масло` | 9, 6, 6 | Good |
| `бмв` | 2 | Works through a synonym in code |
| `ауди`, `шкода`, `фольксваген`, `мерс` | 0 | Only `бмв` and `мерседес` are known in Russian |
| `колодки`, `переобуть`, `сход-развал`, `коробка автомат` | 0 | Everyday words do not match the name of the work |
| `тармаза`, `шиномантаж` | 0 | Typing mistakes are not tolerated |
| `замена масал` | 9 | Matches the word "замена", so the results are only accidentally right |
| `замена масла bmw` | 10 | The right one is first, but any single word is enough to match |
| `ремонт рейки` | 9 | Nobody offers it; everything with "ремонт" is shown |
| `wymiana oleju`, `przeglad`, `Pulawska`, `mokotow` | 0 | No Polish names of works; Polish letters are required |
| `zamena masla` | 0 | No transliteration |
| `22 000 00 01` | 0 | A phone is found only in the full `+48…` format |
| `открыто сейчас масло`, `масло недорого` | 6, 6 | Conditions in the text are ignored |

### Step 1: understand the words

- Table `tag_aliases` (`tag_id`, `alias`, `normalized`, `locale`), edited in the admin panel. It replaces the synonym map in `internal/search/query.go`.
- Normalize both sides the same way: lower case, `ё` to `е`, Polish letters to plain ones (`ł` separately, it is not a letter with an accent), punctuation removed.
- Typing mistakes: `pg_trgm` similarity against aliases and service names. The threshold is chosen on the test set below.
- Wrong keyboard layout (`vfckj` for "масло") and transliteration.
- Phone: compare digits only, match by ending.

First aliases:

| Tag | Aliases |
|---|---|
| Volkswagen | фольксваген, фольц, vw |
| Škoda | шкода, skoda |
| Audi | ауди |
| Mercedes-Benz | мерседес, мерс, mercedes, mb |
| BMW | бмв, бэха, beemer |
| Замена масла | масло, поменять масло, то, wymiana oleju, olej |
| Замена тормозных колодок | колодки, тормоза, klocki hamulcowe, klocki |
| Шиномонтаж | переобуть, шины, резина, wymiana opon, opony, wulkanizacja |
| Развал-схождение | сход-развал, развал, geometria, zbieżność |
| Ремонт АКПП | коробка автомат, автомат, automatyczna skrzynia |
| Диагностика подвески | стучит подвеска, стук, stuki w zawieszeniu |
| Заправка кондиционера | кондей не холодит, nabicie klimatyzacji |
| Техосмотр | то, przegląd, badanie techniczne |

"ТО" means both maintenance and inspection. Show both suggestions and let the person choose.

### Step 2: understand the request

Parse the text into parts, then search by parts: make, model, work, district or address, conditions ("открыто сейчас", "недорого", "рядом", "сегодня"), and the rest as text.

- "замена масла bmw мокотув сегодня" becomes three removable chips and a filter by free time.
- Recognised work and make are required together. If nothing matches, relax one condition and say so: "Точных совпадений нет, показываем замену масла для всех марок".
- Suggestions while typing, in groups: works, makes, services, addresses. New endpoint `GET /api/v1/search/suggest`; target under 100 ms on the server.

### Step 3: rank by usefulness

Exact offer with a price, then make, free time soon, distance, open now, verified, complete card. Paid placement, if it ever appears, is labelled and separate.

### Step 4: go further

- By symptom: "скрипит при торможении" leads to brake diagnostics with an explanation of why.
- By garage: "Что пора сделать" for the selected car.
- Price for the work across the city: range and median, once there are enough priced offers.
- Compare up to three services. Saved search with a notification about a free slot.
- By voice and by photo of a warning light: only after the steps above work well.

### How to know it got better

- A file with at least 100 real queries and expected results, run as an integration test. Start with the 39 above.
- `analytics_events` already allows a `search` event. Record the text without personal data, the number of results and the click.
- Track the share of searches with no results and the share that lead to a card or a booking.

## 7. Makes and works

Migration `000013_reference_data` loads the makes and works with order, groups, default intervals and aliases.

The first eight makes follow a [CEPiK fleet snapshot of April 2022](https://cepikstats.pl/analizy/najpopularniejsze-marki-samochodow-polska), the most recent one by make that was found: Volkswagen, Opel, Ford, Fiat, Škoda, Renault, Audi, Toyota. FSO and Polski Fiat were in the top ten but were moved to the end: that register also counts cars that are no longer used. The order of the rest is an estimate.

Next:

- Migration: `tags.sort_order`, a group for works (maintenance, brakes, wheels, engine, electrics, body, care), and default intervals in km and months.
- Move the list into a migration or a deploy step, because production needs it too.
- Models by make: a separate table. Choose a source and check its licence first.
- Garage endpoints for the full list: the public ones return only tags that some service already uses.

In the garage:

- **Make** is a searchable select with popular makes first and "Другая марка" for free text.
- **Work** in a record or a reminder is the same kind of select and is optional. Selecting it fills in the title and suggests an interval.
- Store both `work_tag_id` and the text. With the link, a service report finds the right reminder without guessing by name.

## 8. Garage

### What others do

From the products' own pages; CARFAX Car Care could not be opened, so it is not covered.

| Product | Worth taking |
|---|---|
| [Drivvo](https://www.drivvo.com/en) | Cost per km and per month; shows when fuel consumption gets worse; insurance and registration reminders |
| [Fuelio](https://fuel.io/) | By date or mileage, whichever comes first; total cost of ownership; receipt scanning; free CSV export |
| [Simply Auto](https://simplyauto.app/) | Several receipts per record, PDF receipts; several drivers |
| [LubeLogger](https://docs.lubelogger.com/) | Recurring reminders that renew themselves; viewer, editor and manager access; report export |

None of the pages read mentions history arriving from the workshop by itself. That is what Garage can do differently.

### What to build

1. **Home of the car**: what is due next, mileage, spent this year, last visit. One button "Добавить": work, fuel, mileage, document.
2. **Quick start**: make, model and mileage are enough. Then offer a ready set of reminders with typical intervals that the driver can change.
3. **Mileage without effort**: every record, refuelling and visit updates it. Estimate the current value from the average and ask to confirm once a month.
4. **Reminder leads to action**: "Записаться" opens search with the work and the car selected.
5. **Documents**: insurance, inspection and registration with expiry dates, photos and files.
6. **Attachments** on every record: photo or PDF of the receipt.
7. **Delete** a car, record and reminder with undo. Today nothing can be deleted.
8. **Costs**: by month, by type, per km.
9. **History for sale**: a PDF or a link with an expiry date. Records confirmed by a service are marked. Plate, VIN and prices are hidden unless the driver shows them.
10. **Family access**: view or edit.

Intervals are always editable and shown as a suggestion, with a note to follow the car's manual.

## 9. Notifications

- Write an event to `outbox_events` in the same transaction as the change; a separate worker sends it, retries and records failures.
- Channels behind one interface: SMS, Telegram, push, email. For development, [Buggregator](https://docs.buggregator.dev/config/sms.html) as a local SMS trap.
- Telegram for services first: a button in the cabinet opens the bot with a one-time link. A new booking arrives with "Принять", "Другое время" and "Отклонить".
- SMS only for sign-in and claim codes, and for important changes if there is no other channel.
- Each person chooses channels and quiet hours. Notification text contains no more personal data than needed.

| Event | Service | Driver |
|---|---|---|
| New booking or request | at once | confirmation |
| Time proposed, moved, cancelled | at once | at once |
| Reminder of the visit | morning list | the day before and 2 hours before |
| Report ready | | at once |
| Maintenance due | | in advance and on the day |

## 10. Work report from a photo

### Flow

1. The mechanic opens today's visit and presses **"Готово"**. The camera opens.
2. They photograph the work sheet in any form. The photo uploads in the background.
3. The recognised draft appears: works, parts, total, mileage, recommendations. Uncertain lines are highlighted.
4. They correct it if needed and press **"Отправить клиенту"**.
5. The driver receives "Отчёт готов" and presses **"Добавить в гараж"**.
6. In one transaction: visit, garage record with the price and photo, new mileage, and each matching reminder moved.

Without a photo the same screen works by hand: the booked work is already in the list, so only price and mileage are left. That must be fast too.

### Moving a reminder

- Match by `work_tag_id`. If there is no match, ask the driver which reminder to close, or offer a new one.
- Next due mileage = mileage at the visit + interval. Interval order: the driver's own, then the service's recommendation, then the default for the work.
- Example: oil changed at 120,000 km with an interval of 7,000 km gives 127,000 km. Do not add 7,000 to the old due mileage.
- Date and mileage both move; whichever comes first applies.
- Without mileage in the report only the date moves, and the driver is asked for the mileage.
- A corrected report updates the same garage record and recalculates the reminder. No duplicates.

### Recognition

- Interface `ReportRecognizer`: takes a stored image, returns lines, total, currency, mileage and confidence for each field.
- Now: `MockRecognizer` returns a fixed result from a file after a short delay, and also a "could not read" and a "partly read" case, so that every screen can be built and tested. It is visibly marked as a demo and refused in production.
- Later: a real model behind the same interface. Its output is always a draft: never sent without a person, amounts are checked against the total, text in the photo is treated as data.
- Remove GPS and other metadata from photos before saving. Today photos are published with them.
- Before sending photos to an outside provider: a data processing agreement, retention period and notice to the user. A sheet may contain name, plate, VIN and phone.

### Data

`work_orders` already fits: customer, car, lines, totals, versions and history. Add the link to the booking on creation, `garage_vehicle_id`, mileage, source photo, recognition result, and `work_tag_id` on lines. On `garage_maintenance_entries` add the link to the work order, unique, so that a repeated confirmation adds nothing.

A visit without a booking is found by the phone number. If the customer has no account, the report waits and appears after they sign in with that number.

## 10a. Booking by day (not started, needs a decision)

**Owner's point (2026-12-24):** this is not a haircut. Apart from an oil change or tyres, most jobs take longer than an hour, so hour slots do not fit. A client should be able to bring the car on Tuesday, possibly for the whole day.

### Proposal: two kinds of booking, chosen per offer

| | By time | By day |
|---|---|---|
| For | Oil, tyres, washing, inspection, diagnostics | Repairs, body work, transmission, anything with an unknown duration |
| Client chooses | Day and start time | Day, and when to bring the car: a drop-off window such as 8:00-10:00 |
| What it takes | Its length on one post | One of the places for cars that day, not particular hours |
| Client sees | "Вторник, 10:00, около 1 часа" | "Вторник, привезти с 8:00 до 10:00. Когда забрать, сервис сообщит" |
| Several days | No | Yes: the service sets or extends the expected day of return |

- The service sets **how many cars it takes per day** for day bookings, for each weekday. Closed by default, like the hours.
- The kind of booking is a property of the offer, with a default from the type of work, which the service can change.
- "Другая работа, опишу в комментарии" is by day, because nobody knows the duration.
- After the inspection the service sends the price and the expected return; the client agrees. The stages fit the work report: accepted, in work, ready, returned.
- Notices: "Машина готова" matters more here than a reminder two hours before.

### Data and rules

- Protection against too many cars on one day must hold under concurrency. A count in Go alone is not enough. Option: numbered places per day with a unique constraint on (point, date, place); a booking over several days takes a place on each of them.
- A post that is busy with hourly bookings and the places for the day are counted separately at first. The service decides how to divide its capacity.
- Hourly bookings keep `booking_resource_intervals` and its exclusion constraint.
- The date is a local date of the service, without a time zone conversion.

### Questions

1. Are the two kinds enough, or do small services want only days, with no hours at all?
2. Does a day booking confirm itself while places are left, or does the service always confirm?
3. May the client choose several possible days, so that the service picks one?
4. Who sets the length of a job in days: the offer in advance, or the service after the inspection?

## 11. Order of work

Each stage is useful by itself and ends with a check in the browser.

| Stage | Contents | Done when |
|---|---|---|
| 0. Safety | Sign-in for bookings and the service side, access checks by membership, code limits, cleaning photo metadata | A stranger cannot read or change someone else's booking |
| 1. Connect a service | Section 4, new navigation, cabinet pages, access | A new owner reaches a working cabinet in under 3 minutes without help |
| 2. Search basics | Aliases, typing mistakes, Polish letters, suggestions, test set | All queries of the test set except the Polish ones give the expected result, no accidental matches |
| 3. Link the car | `garage_vehicle_id` and plate in booking, make and work selects, default intervals | A booking made with a garage car keeps the link |
| 4. Notifications | Outbox worker, Buggregator, SMS codes, Telegram for services | A booking reaches the service within seconds |
| 5. Work report | Manual report, then the photo with the mock, transfer to the garage | Photo to garage record in under a minute; the reminder moves |
| 6. Garage extras | Documents, attachments, deletion, costs, history for sale | |
| 6a. Booking by day | Section 10a, after the questions there are answered | A repair can be booked for a day without choosing an hour, and a day cannot be overfilled |
| 7. Search further | Request parsing, ranking by free time, symptoms | Fewer searches with no results |

Stage 0 is first because stages 1, 3 and 5 put more personal data behind endpoints that are open today: creating, confirming and cancelling bookings and `/api/v1/local/*` need no sign-in. A booking is also attached to an account by the phone number typed in the form.

Also needed along the way:

- Closed time: one small table and a screen in the schedule for breaks, holidays and single closed hours.
- Default time zone: a service created without one gets `UTC`. Stage 1 lets people create services, so make the zone required there.
- Android: it talks to the API directly and will need the same fields. Plan it after stage 5.

## 12. Open questions

1. How long does the current owner have to answer an appeal, and what if they do not?
2. May one person own several services, and is there a limit?
3. Should a driver confirm every report, or only the first from each service?
4. Which Polish SMS provider, and who pays for messages to services?
5. Which languages does the interface need besides Russian? The market is Poland.
6. Will services pay, and for what? This affects ranking and access.
