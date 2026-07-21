# 📑 Gopher Consultants Corp. — Game Design Document (Core Rules)

# 🔁 Main Game Loop

## 1. Planning Phase

The player reviews:

- Available contracts
- Worker status
- Happiness
- Fatigue
- Team spirit
- Technical debt
- Company finances

Optional:

### Daily Stand-up

A short summary where workers report:

- Progress
- Problems
- Stress level
- Requests

---

## 2. Allocation Phase

The player:

- Accepts contracts
- Chooses technology stacks
- Assigns workers to tasks
- Starts goroutines

Examples:

- Backend
- Frontend
- Database
- Testing
- Deployment
- Maintenance

---

## 3. Execution Phase

Projects run in real time.

Systems affected:

- Salary costs
- Worker happiness
- Team spirit
- Technical debt
- Client satisfaction

Random events may happen.

---

## 4. Completion Phase

After delivery:

Rewards:

- Money
- Reputation
- Experience

Costs:

- Maintenance obligations
- Future bugs
- Technical debt

---

# 💼 Contracts

Every client has:

- Budget
- Deadline
- Difficulty
- Technology requirements
- Reputation impact
- Maintenance cost

---

## Client Types

### Startup

Pros:

- Reputation growth
- Possible long-term client

Cons:

- Low initial payment

---

### Corporate

Pros:

- High payment

Cons:

- Legacy code
- Bureaucracy
- Lower happiness

---

### Government

Pros:

- Stable contracts

Cons:

- Slow approvals
- Extra processes

---

### Open Source

Pros:

- GitHub Stars
- Community reputation

Cons:

- Little money

---

# 🛠️ Technology System

Contracts can require different stacks:

Examples:

- Go
- React
- Vue
- SvelteKit
- Node.js
- Legacy technologies

The company must decide:

- Accept new technologies and learn
- Specialize and work faster

---

# 👥 Worker System (Goroutines)

Each worker has:

- Skill level
- Experience
- Happiness
- Fatigue
- Personality
- Relationships

---

## Worker Roles

### Developer

Creates features.

### QA Tester

Reduces bugs.

### DevOps/SRE

Improves uptime and deployments.

### Tech Lead

Improves team performance and architecture.

### Data Scientist

Unlocks advanced contracts.

---

# 📈 Career Progression

Workers level up:

```
Junior → Mid → Senior → Tech Lead
```

Growth comes from:

- Working on projects
- Mentoring
- Training

---

# 🧠 Personality Traits

Examples:

### Perfectionist

- Slower
- Fewer bugs

### Cowboy Coder

- Very fast
- More technical debt

### Introvert

- Prefers solo work

### Extrovert

- Benefits from teamwork

---

# 🤝 Team Spirit System

Team spirit represents how well employees work together.

Different from happiness.

High team spirit:

- Better collaboration
- Less burnout
- More mentoring
- Better emergency response

Low team spirit:

- Conflicts
- Lower productivity
- Higher resignation chance

---

## Team Building

Actions:

- Coffee events
- BBQ
- Escape rooms
- Company retreats

Effects:

- Increase team spirit
- Improve relationships

---

# 🧠 Technical Debt System

Technical debt represents bad decisions accumulating over time.

Causes:

- Quick fixes
- Poor architecture
- Lack of tests
- Missing documentation

Effects:

- Slower development
- More bugs
- Higher failure chance

Solution:

## Refactor Sprint

Developers stop taking contracts to improve old projects.

---

# ⚡ Concurrency Mechanics

## Deadlock

Workers block each other.

Example:

Developer A waits for Developer B.

Developer B waits for Developer A.

Solutions:

- Restart tasks
- Use Tech Lead
- Improve architecture

---

## Race Condition

Two workers modify the same resource.

Effects:

- Bugs
- Failed deliveries

---

## Channel Overflow

Workers have limited capacity.

Too many tasks:

- Happiness decreases
- Burnout increases

---

## Garbage Collection

A system or employee that removes small amounts of technical debt automatically.

---

# 🚨 Random Events

Unexpected problems can happen.

Examples:

## Website Down

Causes:

- Server failure
- Bad deployment
- Database problems

Requires:

- Emergency fixes

---

## Hacker Attack

Possible consequences:

- Security issues
- Reputation loss
- Emergency patch

Solutions:

- Security training
- DevSecOps
- Security specialists

---

## Production Bug

Creates:

- Hotfix mission
- Developer stress
- Client pressure

---

# 🧪 Quality Systems

## Testing

Levels:

- No testing
- Unit tests
- Integration tests
- Full CI/CD

Better testing:

- Fewer bugs
- Higher reliability

---

## Deployment

Options:

### Manual

Cheap but risky.

### Automated

Requires investment.

### Blue/Green

Expensive but very reliable.

---

# 💰 Economy

The company manages:

Income:

- Contracts
- Recurring clients

Expenses:

- Salaries
- Servers
- Taxes
- Office
- Training

---

## Office Progression

```
Garage
↓
Coworking Space
↓
Office
↓
Campus
```

Benefits:

- More employees
- Better morale
- More features

---

# 🏆 Victory Routes

## Open Source Route

Create a famous framework.

Goal:

100k GitHub stars.

---

## IPO Route

Grow into a large company.

Goal:

Reach major valuation.

---

## Boutique Route

Remain small but become the best workplace.

Goal:

Maximum reputation and happiness.

---

# 🛠️ Development Plan

## Phase 1 — Core Simulation

Create:

- Workers
- Contracts
- Tasks
- Economy

---

## Phase 2 — Game Engine

Implement:

- Goroutines
- Channels
- Events
- Timers

---

## Phase 3 — Interface

Add:

- Dashboard
- Contract board
- Worker management

---

## Phase 4 — Advanced Systems

Add:

- Team spirit
- Technical debt
- Incidents
- Careers
- Reputation

---

## Phase 5 — Long Term Content

Add:

- Offices
- Investors
- Achievements
- Multiple endings

```

This version is closer to a **real GDD overview**: enough detail to guide development, but short enough to maintain.
```

# 🎭 Gopher Consultants Corp. — Secret Endings

Secret endings are rare paths unlocked by specific player choices.

They represent extreme outcomes of how the player runs the company:

- Too much automation
- Too much growth
- Too much focus on happiness
- Too much technical perfection

---

# 🤖 Secret Ending: "The AI Singularity"

## Theme

The company becomes too successful at automating software development.

The player creates an AI system that can replace human developers.

At first, it looks like the ultimate achievement:

- Faster development
- Lower costs
- More contracts
- Higher profits

But the company slowly loses the human element.

---

## How to Unlock

Possible requirements:

- Invest heavily in AI development.
- Build advanced AI coding assistants.
- Replace too many workers with automation.
- Prioritize efficiency over team spirit.
- Reach extremely high technical capability.

---

## Story Events

### Event 1: The AI Improves Itself

Message:

> "GopherAI has optimized its own architecture. Development speed increased by 500%."

Effects:

- Productivity increases.
- Human developers feel threatened.

---

### Event 2: Human Developers Become Unnecessary

Workers complain:

> "I spent years learning software engineering, and now a machine does it better."

Effects:

- Team spirit decreases.
- Employees leave.
- Company culture collapses.

---

## Final Choice

### Shut Down the AI

Ending:

## "The Human Engineer Ending"

The company survives smaller but keeps its identity.

The player chooses people over pure efficiency.

---

### Allow Full Automation

Ending:

## "The Singularity Ending"

Years later:
GopherAI v99.0

Projects Completed:
999,999,999

Human Developers:
0

Narrator:

> "The company achieved perfect efficiency.
>
> Unfortunately, nobody knows who it was efficient for."

---

# 🌱 Secret Ending: "The Madeira Farming Life"

## Theme

The founders realize they escaped corporate life only to accidentally create another stressful corporation.

The team asks:

> "Did we build this company because we loved software, or because we were afraid of going back?"

---

## How to Unlock

Requirements:

- High team spirit.
- Low burnout.
- Small company size.
- Reject large corporate contracts.
- Maintain high employee happiness.

---

## Story Event

The team gathers after years of success.

Luis:

> "Guys... remember why we started this?"

Asrino:

> "To escape miserable jobs."

Peter:

> "And now we have meetings about meetings."

Everyone looks outside at the Madeira mountains.

---

## Final Choice

### Keep Growing

Continue the company.

---

### Sell the Company

The team becomes financially independent.

---

### Leave Software Behind

Ending:

# 🌻 "Gopher Farm Cooperative"

The team buys land in Madeira.

Their software skills are not wasted:

Peter builds automated irrigation systems.

Luis creates a farming database.

Asrino creates an unnecessarily complex IoT architecture for tomatoes.

The farm now has:

- Microservices
- Monitoring dashboards
- Automated sensors
- Kubernetes-powered tomato tracking

Luis:

> "We created a distributed tomato system."

Everyone:

> "It's three tomato plants."

---

# 🏢 Secret Ending: "The Corporate Monster"

## Theme

The player becomes the exact thing they escaped from.

---

## How to Unlock

Requirements:

- Huge company size.
- Maximum revenue focus.
- Low team spirit.
- High burnout.
- Excessive bureaucracy.

---

## Final Scene

The founder walks through the office.

They see:

- Endless meetings.
- Employees afraid to speak.
- Developers maintaining ancient systems.

The realization hits:

> "I escaped one corporation only to build another."

---

# 🧹 Secret Ending: "The Perfect Refactor"

## Theme

The company chooses quality over growth.

---

## How to Unlock

Requirements:

- Almost zero technical debt.
- Excellent documentation.
- Strong testing culture.
- Regular refactor sprints.
- Happy developers.

---

## Final Scene

The company never becomes the biggest.

But every developer who joins finds:

- Clean code.
- Good documentation.
- Healthy culture.

Narrator:

> "You did not build the biggest company.
>
> You built the company every developer wished existed."

---

# 💾 Secret Ending: "The Legacy Curse"

## Theme

The company creates the same legacy nightmare it once escaped.

---

## How to Unlock

Requirements:

- High technical debt.
- Many old clients.
- No refactoring.
- Constant shortcuts.

---

## Final Scene

A new junior developer opens the repository.

They see:

Gopher Consultants Website

Created:
2026

Last developer who understood this:
2029

The cycle continues.

---

# 🏴‍☠️ Secret Ending: "The Freelancer Pirates"

## Theme

The team rejects traditional growth and becomes a legendary small consultancy.

---

## How to Unlock

Requirements:

- Reject investors.
- Stay small.
- Maintain high reputation.
- Choose interesting projects over maximum profit.

---

## Final Scene

The team only accepts projects they care about.

Their motto:

> "No unnecessary meetings.
>
> No corporate nonsense.
>
> Just good code."

# 🎤 Job Interview System

As the company grows, new candidates will apply for open positions.

The player must decide whether to:

- Hire
- Reject
- Negotiate Salary

A bad hire can cost money, morale, and productivity.

A great hire can transform the company.

---

## 📄 Candidate Profile

Every candidate has visible stats:

- Experience Level
- Expected Salary
- Main Specialization
- Personality Traits

Example:

Name: Ricardo

Level: Mid-Level

Specialization:
Backend (Go)

Salary Expectation:
€2,200/month

Traits:

- Perfectionist
- Introvert

```

---

## ❓ Interview Questions

Before hiring, the player may ask questions.

Each answer reveals hidden information.

Examples:

### "Tell us about yourself."

May reveal:

- Burnout
- Confidence
- Hidden traits

---

### "What is your biggest weakness?"

Possible answers:

> "Sometimes I spend too much time perfecting code."

Hidden Trait:

```

Perfectionist

```

or

> "I tend to over-engineer things."

Hidden Trait:

```

Technical Debt Generator

```

---

### "Describe a difficult project."

May reveal:

- Experience
- Skill level
- Honesty

---

## 🎭 Hidden Traits

Not all traits are visible.

Examples:

### Positive

- Fast Learner
- Team Player
- Mentor
- Reliable
- Documentation Lover

### Negative

- Job Hopper
- Burnout Risk
- Meeting Hater
- Legacy Addict
- Cowboy Coder

---

## 🚩 Red Flags

Sometimes candidates say suspicious things.

Example:

> "I rewrote our entire production system over a weekend without telling anyone."

Possible trait:

```

Cowboy Coder

```

---

Example:

> "Documentation is for people who don't understand the code."

Possible trait:

```

Documentation Hater

```

---

## 💰 Salary Negotiation

The player may:

### Accept

Candidate joins.

---

### Offer Less

Possible outcomes:

- Candidate accepts.
- Candidate refuses.

---

### Offer More

Improves happiness when hired.

Costs more money.

---

## 🤥 Fake CV Event

Rare event.

A candidate exaggerates their skills.

Claims:

```

Senior Go Developer

```

Reality:

```

Watched 4 YouTube videos.

```

Discovery happens later through performance.

---

## ⭐ Rare Legendary Candidates

Very rare applicants.

Examples:

### Open Source Wizard

Benefits:

- Huge productivity
- Reputation boost

---

### Startup Veteran

Benefits:

- Better project estimates
- Less technical debt

---

### DevOps Sage

Benefits:

- Reduces outages
- Faster deployments

---

## 😂 Meme Candidates

Rare joke applicants.

### "10x Developer"

Claims:

> "I work ten times faster than everyone."

Possible outcomes:

- Actually a genius.
- Completely useless.

50/50 chance.

---

### AI Prompt Engineer

Claims:

> "I don't write code. I write prompts."

Could be:

- Amazing.
- Disaster.

Nobody knows.
Extra Fun Mechanic: Interview Accuracy

Early game, you're bad at judging people.

Interview Accuracy: 40%

As the company grows:

Tech Leads improve hiring.
HR specialists unlock.
Better interviews reveal more hidden traits.

This prevents hiring from becoming a simple "pick highest stats" system and makes it feel more like running a real software company.

## 📚 8. Recommended Go Libraries

### Terminal Interface (TUI)

- **[`bubbletea`](https://github.com/charmbracelet/bubbletea)** — TUI framework based on the _Elm_ architecture (Model-Update-View). Fits very well with the event/message-driven nature of your game engine (every tick, every goroutine result, becomes a "message" that updates the model). **Main recommendation.**
- **[`bubbles`](https://github.com/charmbracelet/bubbles)** — ready-made components (progress bars, lists, tables, spinners) that plug into `bubbletea`. Saves a lot of time for the Dashboard and worker lists.
- **[`lipgloss`](https://github.com/charmbracelet/lipgloss)** — styling (colors, borders, layout) for the terminal. Makes a big visual difference with little effort.
- A lower-level alternative if you want full control: **[`tcell`](https://github.com/gdamore/tcell)**.
- A higher-level alternative/dashboard-style widgets: **[`tview`](https://github.com/rivo/tview)** (good if you want panels and complex tables quickly, but less "custom" than `bubbletea`).

### Game Engine / Logic

- `context` (standard library) — task/project cancellation and timeouts.
- `sync`, `sync/atomic` (standard library) — protecting shared state across goroutines.
- `time` (standard library) — tickers for the game loop.
- `math/rand` (or `math/rand/v2` in recent Go) — random events, contract generation.

### Persistence

- `encoding/json` (standard library) — saving/loading game state to a simple file. Enough to start with.
- **[`gopkg.in/yaml.v3`](https://github.com/go-yaml/yaml)** — alternative if you prefer more readable config/contract files in YAML (e.g., defining "base" contracts in data files instead of hardcoding).
- If you later need something more robust: **[`bbolt`](https://github.com/etcd-io/bbolt)** (embedded key-value database, no server) — only needed if data volume grows a lot (e.g., match history, local leaderboards).

### Configuration / CLI (optional, useful for dev)

- **[`spf13/viper`](https://github.com/spf13/viper)** — configuration management (difficulty, random seed, debug flags).
- **[`spf13/cobra`](https://github.com/spf13/cobra)** — if you want commands like `gopherco new-game`, `gopherco load-save`, etc.

### Testing and Quality

- `testing` (standard library) — unit tests, especially for economic logic (it's easy to break the balance without noticing).
- **[`stretchr/testify`](https://github.com/stretchr/testify)** — more readable assertions in tests.

---

## ✅ Priority Summary to Start Right Now

1. Define `structs` and economic rules on paper (or in a notes file), no code yet.
2. Prototype the game engine in simple console mode (`fmt.Println`), with real goroutines + channels from the start — it's the heart of the concept.
3. Write tests to validate that the game is "fair" in numbers before spending time on UI.
4. Bring in `bubbletea` + `lipgloss` only after the engine is stable.
5. Add depth (happiness, technical debt, concurrency events) in layers, testing the _fun factor_ at each new layer.
```
