---
exam: cba
lang: en
level: Associate
summary: Prepare a Backstage project for local development, deployment, and customization. Work with its architecture,
  TypeScript build and package workflows, configuration, production infrastructure, software catalog ingestion,
  frontend and backend plugins, React customization, and Material UI.
audience: Administrators and developers preparing for the Certified Backstage Associate exam who can use a terminal.
goal: Build a local Backstage application and distinguish setup, frontend, backend, and data configuration issues.
topics:
- Create and run a standalone project, manage dependencies, and use TypeScript checks and builds
- Configure Backstage and deploy the application with production data services
- Understand frontend, backend, and catalog architecture
- Register and automate catalog ingestion, then diagnose processing issues
- Customize plugins, React extensions, and Material UI components
origin: ai-draft
status: draft
sources:
- url: https://backstage.io/docs/getting-started/
  title: Standalone Installation (Backstage)
  checked: '2026-12-13'
  expect:
  - create your own Backstage customizable app
  - not a production-ready installation
- url: https://backstage.io/docs/overview/architecture-overview/
  title: Architecture overview (Backstage)
  checked: '2026-12-13'
  expect:
  - frontend
  - backend
---

Start with a reproducible local app, then follow the work through package installation, type checking, builds, configuration, and deployment. The course covers Backstage's frontend and backend architecture, catalog locations and automated ingestion, entity troubleshooting, plugin extension choices, focused React changes, and Material UI use. The standalone environment is useful for evaluation and development. Production deployment requires its own operational design, persistent data services, and operational checks.
