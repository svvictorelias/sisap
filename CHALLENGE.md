# Full Stack Engineering Challenge: Brand Protection Monitor (PoC)

## Overview

Build a **Proof-of-Concept (PoC) web application** that actively monitors a public **Certificate Transparency (CT) log** to detect potential **brand phishing or domain abuse**.

This assignment is designed to evaluate **technical**, **architectural**, and **communication** skills in a time-boxed, real-world scenario.

### Project Layout

This is a **monorepo** project:

- **Frontend** — React + TypeScript powered by **Vite**.
- **Backend** — **Golang** service (CT Log consumer + REST API).
- **Database** — PostgreSQL.

> Data structures / types (Go structs, TS types, DB schema) are intentionally **not defined yet** — they will be modeled during implementation.

### Time Budget

- **Suggested:** 2–3 hours.
- **No strict time limit.**
- Submit code along with a description of any planned features that remain incomplete.

---

## 1. Core Objectives

Create a full-stack application that achieves the following:

1. **Monitor** — Connect to a specific CT Log and retrieve recent certificate entries.
2. **Process** — Check the certificate domains (**Common Name** and **Subject Alternative Names**) against a user-defined list of keywords.
3. **Display** — Provide a web interface to manage keywords, view processing status, and highlight matching certificates.
4. **(Bonus)** **Export** — Allow users to export the results (matched certificates) to a CSV file.

---

## 2. Required Technology Stack

Adherence to this stack is a **key evaluation criterion**.

| Component         | Technology   | Primary Role                                                              |
| ----------------- | ------------ | ------------------------------------------------------------------------- |
| **Backend**       | Golang (Go)  | CT Log Consumer, Keyword Processor, REST API/Service.                     |
| **Database**      | PostgreSQL   | Persistent storage for keywords, matched certificates, and monitor state. |
| **Frontend UI**   | React        | Interactive dashboard for configuration and display.                      |
| **Styling**       | Tailwind CSS | Utility-first styling for responsive and modern UI.                       |
| **Type Safety**   | TypeScript   | Required for the React frontend and preferred for enhanced development.   |
| **Communication** | REST APIs    | Defines the interface between the Go backend and the React frontend.      |

---

## 3. Implementation Details & Constraints

### 3.1 CT Log Source & Consumption

- **CT Log URL:**
  `https://log.sycamore.ct.letsencrypt.org/2026h1/ct/v1/get-roots`
- **Performance Note (PoC Scope):**
  - You are **not required** to process the entire volume of the CT log in real-time.
  - The Go backend should retrieve a **fixed, recent batch** of certificates (e.g., the last **100 entries**) **periodically** (e.g., every **minute**) to demonstrate the core monitoring loop.
  - **No need to store all certificates** — only those that trigger on a keyword.
- **HINT:** Use the `get-entries` function defined in **RFC 6962** (Certificate Transparency) to retrieve a batch of certificates, leveraging the information from the latest **Signed Tree Head (STH)**.

#### Example response from `GET /ct/v1/get-roots`

Source: `https://log.sycamore.ct.letsencrypt.org/2026h1/ct/v1/get-roots`

The endpoint returns a JSON object with a `certificates` array. Each entry is a **base64-encoded DER** X.509 root certificate accepted by the log:

```json
{
  "certificates": [
    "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"
  ]
}
```

> `get-roots` lists the trusted root CAs accepted by the log. The **actual certificate monitoring** is done against entries returned by **`get-sth`** + **`get-entries`** (per RFC 6962).

### 3.2 Feature Requirements

| Feature                  | Description                                                                                                                                                                |
| ------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Keyword Management**   | The frontend must allow a user to **add / remove / view** the list of keywords being monitored. These keywords must be **persisted in PostgreSQL**.                        |
| **Certificate Matching** | The Go service must **parse certificate data** and identify if the **Common Name (CN)** or any **Subject Alternative Name (SAN)** contains a monitored keyword.            |
| **Monitoring Dashboard** | Display the list of matched certificates (**domain, issuer, date, matched keyword**). Matched entries must be **prominently highlighted** (e.g., color-coded).             |
| **Status Feedback**      | The UI must clearly show the user that the monitor is **active and processing**. Display metrics such as the **total number of certificates processed in the last cycle**. |
| **Export Functionality** | Implement a **backend endpoint** and a **frontend button** to download all currently stored matched certificates into a **CSV file**. _(Bonus)_                            |

### 3.3 Project Rules & Submission

#### Code Usage

- **AI usage is required where possible** and you are encouraged to use the internet and 3rd-party code/libraries.
- The creator is expected to **understand and be able to explain** the functionality and to have **verified any AI-generated code**.

#### Deliverables

1. **Zip file** containing all source code (including any 3rd-party dependencies used).
2. **Detailed `README.md`** with the following sections:
   - **Setup / Running Instructions** — How to install dependencies and run the backend/frontend components (including database setup).
   - **Implemented Features** — A clear list of which features were completed.
   - **Design Decisions / Ambiguities** — Architectural choices, interpretations of ambiguous requirements, or trade-offs made.
   - **Limitations & Known Bugs** — Outstanding issues or features not completed due to time constraints, along with an outline of your intended solution.

---

## 4. Evaluation Criteria

Your submission will be evaluated on:

- **Functionality** — Does the program work and deliver all required features, especially the **core monitoring, matching, highlighting**, and **CSV export**?
- **Code Quality** — Idiomatic use of **Go** and **TypeScript**, clean and readable code, and effective use of comments.
- **Architecture** — Clear **separation of concerns**, effective use of **REST APIs**, and a **sensible PostgreSQL schema** design.
- **Communication** — Clarity and completeness of the `README.md` file.

---

## Quick Checklist

- [ ] Go backend connects to CT log and polls `get-entries` periodically (~every minute, ~100 entries).
- [ ] Certificate CN + SAN parsing against user-defined keywords.
- [ ] PostgreSQL schema for keywords, matched certificates, and monitor state.
- [ ] REST API between Go backend and React frontend.
- [ ] React + TypeScript + Tailwind CSS dashboard.
- [ ] Keyword management UI (add/remove/view) with persistence.
- [ ] Matched certificates list with highlighting (domain, issuer, date, matched keyword).
- [ ] Monitor status/feedback with processing metrics.
- [ ] CSV export endpoint + frontend download button.
- [ ] Comprehensive `README.md` covering setup, features, decisions, and limitations.
- [ ] Deliver as a Zip including all source and dependencies.
