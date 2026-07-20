# 📑 Gopher Consultants Corp. — Opening Prologue: "Goroutine Spawned"

## Setting: Funchal, Madeira Island

The afternoon sun is blazing outside, but your living room curtains are drawn tight.

For five years, you were the backbone of your company’s backend. You handled the legacy databases, fixed the midnight crashes, and wrote elegant, performant code.

Then came the meeting.

A cold, corporate smile, a speech about _"operational efficiency,"_ and the crushing reality:

**You were being replaced by an AI model.**

Now, your life looks like an unhandled exception.

You spend your days sunk into the couch, watching dramatic novelas, surrounded by empty bottles of Coral beer. Your own internal garbage collector has clearly stopped working, slipping deeper into despair.

**BZZZ.**

Your phone buzzes on the coffee table.

It's a message from your cousin, **Peter**.

> "Hey! I just wrapped up my Master's degree in Computer Science at the University of Madeira. I know you're a senior dev there—do you think you could give me a referral? I'm ready to code!"

You stare at the screen.

You can't bear to tell him you were replaced by a prompt.

But as you look at the Coral bottle in your hand, a spark fires in your brain.

Peter has the fresh academic theory; you have five years of hard-fought industry scars.

Why beg for a seat at someone else's table when you can build your own?

You type back:

> "Forget the referral. How would you like to be Employee #1?"

After some hesitation and a bit of convincing, Peter is in.

But a startup needs more than one fresh graduate.

You open your contacts and dial two of your closest friends, **Luis** and **Asrino**, who have been trapped in the corporate front-end and enterprise matrix for years.

---

### Luis Joins the Mission

Luis answers on the first ring.

In the background, you can hear a server fan whirring like a jet engine and the distinct sound of a compiler taking ten minutes to run.

Before you can even finish saying:

> "Hey, I'm starting a Go agency..."

Luis cuts you off:

> "I don't care what the salary is. If I have to debug this legacy .NET Framework 3.5 WebForms monolith for one more day, I'm throwing my tower into the Atlantic.
>
> I'm drowning in 10,000-line `aspx.cs` code-behind files and ancient XML configurations.
>
> I want to learn something modern, clean, and cross-platform.
>
> I try so hard, but every time I deploy to IIS, the database locks up.
>
> I am the unluckiest dev alive.
>
> I quit. I'm in."

---

### Asrino Escapes the Enterprise Curse

Asrino picks up next, the background noise filled with the chaotic screaming of an enterprise team.

You pitch the dream of clean concurrency and lightweight Go templates.

Asrino doesn't even hesitate:

> "Say less.
>
> I have been cursed by the ancient gods to maintain an Angular 2 app with deep, nested RxJS observables that nobody understands.
>
> My soul is withered.
>
> I'm packing my mechanical keyboard right now.
>
> See you in ten minutes."

---

You clear the empty beer bottles off the table and open your laptop.

The team is assembled.

The garage is empty.

The bank account is dangerously low.

But you have:

- A fresh graduate
- Two traumatized survivors of the legacy framework wars
- A dream

**It's time to spin up your first goroutines.**

---

# 👥 Starting Roster Overview

Because your team comes from heavy enterprise and front-end backgrounds, they will have to learn backend concurrency on the fly.

This creates unique gameplay mechanics for the early game.

| Worker     | Initial Level | Specialties & Traits                                                                                                                                                                                                                                            | Starting Happiness | Backstory & Gameplay Balance                                                                                                 |
| ---------- | ------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------ | ---------------------------------------------------------------------------------------------------------------------------- |
| **Peter**  | Junior        | **Perfectionist** • Slow, but rarely generates bugs.                                                                                                                                                                                                            | **100%**           | The clean slate. He hasn't been corrupted by the industry yet, but lacks real-world speed.                                   |
| **Luis**   | Mid-level     | **.NET Refugee / Unlucky** • High speed on Database & CRUD tasks.<br><br>**Trait (OOP Brainwashing):** High chance to trigger a Deadlock early on by over-complicating data sharing.<br><br>**Trait (Unlucky):** Random negative events trigger 15% more often. | **35%**            | Extremely burnt out. Thrilled to leave Windows Server behind, but his brain is hardwired for giant enterprise architectures. |
| **Asrino** | Mid-level     | **Angular Cursed / Cowboy** • High overall throughput speed.<br><br>**Trait (Cursed):** Generates 20% more Technical Debt by trying to over-engineer simple Go code like an Angular Enterprise Module.                                                          | **45%**            | Traumatized by dependency injection. Codes incredibly fast just to get tasks out of his sight.                               |

---

## 🚀 Starting Team Summary

| Metric           | Value                        |
| ---------------- | ---------------------------- |
| Team Size        | 4                            |
| Cash             | Dangerously Low              |
| Office           | Living Room                  |
| Technology Focus | Go (Golang)                  |
| Company Name     | **Gopher Consultants Corp.** |
| Reputation       | Unknown                      |
| Existing Clients | 0                            |
| Morale           | Questionable                 |
| Dreams           | Unlimited                    |

> **Objective:** Survive long enough to land your first client before the bank account reaches `panic: runtime error`.

---

# 📞 Chapter 1 — The First Contract: "The Madeira Property Listings Incident"

Three days after founding **Gopher Consultants Corp.**, the team is still operating from your living room.

The office is nothing more than:

- A second-hand desk
- Four mismatched chairs
- A dangerously overloaded power strip
- A fridge containing more Coral beer than actual food

The startup has one major problem:

**No clients.**

A talented team with no revenue is just a group of unemployed developers with a GitHub organization.

You refresh your inbox for the hundredth time.

Then:

**BZZZ.**

A new email arrives.

---

# 📧 Incoming Client Request

**From:** Madeira Property Solutions  
**Subject:** Need a Modern Website

The client is a small real estate company located in Funchal.

Their current "website" is technically alive, but barely.

It runs on:

- A forgotten WordPress installation
- Plugins nobody remembers installing
- A theme last updated when smartphones still had physical keyboards

The owner, João, explains:

> "I don't need anything crazy.
>
> I just need a website where people can see our properties, look at photos, and send us messages.
>
> My nephew told me React is what modern companies use.
>
> My budget is €1,500."

You look around the room.

Peter is waiting for his first real project.

Luis is staring angrily at his old .NET laptop.

Asrino is already opening VS Code.

You have a decision to make.

This is the first real test of **Gopher Consultants Corp.**

---

# 🏠 Tutorial Contract: Madeira Property Listings

## Contract Details

| Category          | Details                    |
| ----------------- | -------------------------- |
| Client            | Madeira Property Solutions |
| Project Type      | Real Estate Website        |
| Budget            | **€1,500**                 |
| Deadline          | 14 Days                    |
| Difficulty        | ⭐☆☆☆☆                     |
| Reputation Reward | +5                         |

---

# 📋 Project Requirements

The client wants a simple but professional website.

## Backend Requirements

Technology:

**Go (Golang)**

Features:

- Property management API
- Create properties
- Update properties
- Delete properties
- Search properties
- Contact form endpoint

Database:

- SQLite

---

## Frontend Requirements

Technology:

**React**

Features:

- Landing page
- Property listing page
- Property details page
- Image gallery
- Contact form

---

## Deployment Requirements

The client doesn't know what Docker is.

They simply ask:

> "Can it be online?"

Deployment:

- Single VPS
- Basic Linux server
- HTTPS setup

---

# 🎮 New Gameplay System: Contract Work

From now on, every client follows this loop:

```
Find Client
      ↓
Analyze Requirements
      ↓
Choose Technology Stack
      ↓
Assign Developers
      ↓
Develop Features
      ↓
Deploy
      ↓
Maintain Forever
```

Because **Gopher Consultants Corp.** is an agency, technology is not fixed.

Future contracts may require:

- Go
- React
- SvelteKit
- Vue
- Node.js
- Legacy frameworks
- Whatever strange technology the client already owns

The company is not a product company.

The company is a mercenary squad.

You go where the money is.

---

# 👨‍💻 First Task Assignment

The project is divided into smaller missions.

| Task                  | Difficulty |
| --------------------- | ---------: |
| Setup Go API          |          2 |
| Database Models       |          2 |
| Property CRUD         |          3 |
| Contact Form API      |          1 |
| React Setup           |          2 |
| Property Listing UI   |          2 |
| Property Details Page |          2 |
| VPS Deployment        |          2 |

---

# 🧑‍💻 Developer Assignments

## Peter — The Clean Slate

Assignment:

**React Property Listing UI**

Advantages:

✅ Very careful  
✅ Clean code  
✅ Low bug chance

Disadvantages:

❌ Slow implementation speed

Peter spends three hours designing the perfect component structure.

You ask:

> "Peter, why do we have twelve files for a property card?"

He responds:

> "Because future Peter will thank current Peter."

Future Peter is not currently impressed.

---

# 🗄️ Luis — The Database Survivor

Assignment:

**Go Backend + Database Layer**

Advantages:

✅ Extremely fast CRUD implementation  
✅ Strong database knowledge

Risk:

⚠️ OOP Brainwashing Event

Instead of:

```go
CreateProperty()
```

Luis creates:

```go
PropertyCreationServiceFactoryManagerProvider()
```

The team stares at the screen.

Luis defends himself:

> "Trust me. This architecture can survive a billion properties."

The client has seven properties.

---

## Event Triggered:

### 🧠 Enterprise Reflex Activated

**Technical Debt +2**

Luis remembers:

> "Maybe leaving .NET wasn't enough. I have to leave the mindset too."

---

# ⚡ Asrino — The Speed Demon

Assignment:

**React Frontend Architecture**

Advantages:

✅ Extremely fast development  
✅ High productivity

Risk:

⚠️ Angular Curse

Two days later:

The React app contains:

```text
src/
 ├── core/
 ├── shared/
 ├── features/
 ├── services/
 ├── modules/
 ├── providers/
 └── enterprise/
```

You ask:

> "Why does a five-page website have an enterprise architecture?"

Asrino replies:

> "Because someday this website might become a platform."

The client has 23 visitors per month.

---

## Event Triggered:

### 🏗️ Architecture Overkill

**Technical Debt +3**

---

# 🚀 Project Completion

After two intense weeks:

The website launches.

A property appears.

The contact button works.

Nobody's computer catches fire.

This is considered a massive success.

---

# 💰 Contract Completed

## Payment Received

```text
+ €1,500
```

The company bank account:

Before:

```text
€300
```

After:

```text
€1,800
```

For the first time:

**Gopher Consultants Corp. is profitable.**

---

# 🎉 Team Progress

## Peter

Experience:

+100 XP

Unlocked:

**React Basics**

Effect:

- Frontend tasks +10% speed

---

## Luis

Experience:

+100 XP

Unlocked:

**Go Database Development**

Effect:

- CRUD tasks +15% speed

Negative:

- Still creates suspicious abstractions

---

## Asrino

Experience:

+100 XP

Unlocked:

**React Freedom**

Effect:

- Frontend speed increased

Negative:

- Technical debt generation reduced slightly

---

# ⚠️ New Mechanic Unlocked: Maintenance

The project is finished.

But it is not gone.

The client calls three days later:

> "Hello, can we add a WhatsApp button?"

The team freezes.

The project has entered:

# 🔧 Maintenance Mode

Every completed project now requires ongoing attention.

---

# 📅 Monthly Maintenance Cost

## Madeira Property Listings

| Requirement           |        Hours |
| --------------------- | -----------: |
| Bug fixes             |           2h |
| Dependency updates    |           1h |
| Small client requests |           1h |
| Total                 | **4h/month** |

---

# 🧟 The Legacy Monster Begins

The first project is innocent.

Four hours a month is nothing.

But every contract creates another responsibility.

Eventually:

| Project              | Monthly Maintenance |
| -------------------- | ------------------: |
| Property Website     |                  4h |
| Restaurant App       |                  5h |
| Hotel Booking System |                 12h |
| Internal Dashboard   |                  8h |
| E-Commerce Platform  |                 20h |

Suddenly the company discovers the truth:

> Building software is easy.
>
> Keeping software alive is the real game.

---

# 🏢 Company Status Update

| Metric                |       Value |
| --------------------- | ----------: |
| Team Size             |           4 |
| Cash                  |      €1,800 |
| Active Clients        |           1 |
| Monthly Maintenance   |          4h |
| Reputation            |           5 |
| Technology Experience |  Go + React |
| Office                | Living Room |

---

The company has survived its first mission.

The world now knows the name:

# 🦫 Gopher Consultants Corp.

But one question remains:

**Can four developers survive the endless stream of clients, deadlines, and legacy code waiting for them?**

# 📞 Tutorial Contract #1 — João's BBQ Website

A few days after founding **Gopher Consultants Corp.**, the team is still waiting for their first real client.

Then your friend **João** calls.

> "I heard you started a software company.
>
> I can't really afford to pay you...
>
> But I own a small BBQ restaurant and I need a simple website.
>
> I can pay in food and beer."

The team looks at the company bank account.

```
Balance: €37.42
```

Luis immediately accepts.

> "We're doing it."

---

## 🍖 Contract Details

| Attribute  | Value            |
| ---------- | ---------------- |
| Client     | João's BBQ       |
| Budget     | BBQ + Coral Beer |
| Difficulty | ⭐☆☆☆☆           |
| Stack      | Go + React       |

---

## 🎮 Mechanics Introduced

- Worker Assignment
- Basic Development
- Happiness
- Experience Gain
- Project Delivery

---

## 🎁 Rewards

```text
+ Team Happiness
+ Small Experience Gain
+ First Completed Project
+ Portfolio Piece
```

Most importantly:

```text
Reputation +1
```

---

# 🌐 Tutorial Contract #2 — Build Your Own Website

After delivering João's website, the team realizes something:

> "How are clients supposed to find us?"

The company decides to build its own website.

---

## Website Goal

Promote the company as:

> "Artisanal Software Development.
>
> No AI-generated code.
>
> Built by humans, one bug at a time."

---

## 🎮 Mechanics Introduced

- Internal Projects
- No Immediate Revenue
- Time Management
- Marketing

---

## Website Features

- Company Homepage
- Team Page
- Services
- Contact Form
- Portfolio (João's BBQ)

---

## 🎁 Rewards

```text
Unlock Client Leads
Unlock Reputation Growth
Unlock New Contracts
```

A few days after launch, the inbox finally receives its first paying opportunities.

The real journey begins.

# 🏢 Rival Company Introduced — Duartek Solutions

A few weeks after launching your company website, you discover another local software consultancy:

**Duartek Solutions.**

They are bigger.

They are louder.

They are everywhere.

And somehow they always seem to know about contracts before anyone else.

---

## Company Traits

### Aggressive Sales Team

- More likely to win contracts.

---

### Low Quality Delivery

- Completes projects quickly.

* Generates huge technical debt.
* Often abandons best practices.

---

### Questionable Ethics

May trigger special events:

- Underbids your proposal.
- Tries to poach employees.
- Spreads rumors about your company.
- Promises impossible deadlines.

---

## Reputation

Clients often choose Duartek because they are cheaper.

Months later, those same clients frequently return saying:

> "The previous developers left us with... issues."

These contracts become:

### Legacy Rescue Contracts

Higher difficulty.

Higher rewards.

Higher technical debt.

---

## Rival Meter

Tracks your standing against Duartek.

Possible outcomes:

- Outperform them.
- Lose contracts to them.
- Hire their former employees.
- Eventually drive them out of business.

Or...

Become just like them.
