# Product Requirements Document (PRD)

## Overview & Problem Statement
Users with thousands of container images need an easy way to identify vulnerabilities, prioritize critical/high ones, and take remediation actions at scale. Existing tools produce noisy results and are not intuitive for large-scale operations.

## Target Users & Personas
- SecOps Engineer: Ensures compliance and vulnerability management.
- DevSecOps Lead: Needs aggregated view across registries and teams.
- Platform Engineer: Wants smooth integration with existing CI/CD.

## Goals & Success Metrics
- Identify critical/high severity images within 30s.
- Reduce mean time to remediation by 30%.
- Handle 100k+ images without performance degradation.

## User Stories & Acceptance Criteria
- As a SecOps engineer, I can filter images by severity.
  - Acceptance: Filtering returns results in < 2s and counts match data.
- As a DevSecOps lead, I can export CSV/JSON reports for compliance audits.
  - Acceptance: Export completes under 10s.

## Functional Requirements
- **Dashboard**: KPIs, severity distribution, trends.
- **Image Catalogue**: Search, filter by repo/tag/severity/fix-available.
- **Image Details**: Vulnerability list with CVE, severity, fix version, advisory link.
- **Bulk Actions**: Export, create tickets (Jira/GitHub).
- **Notifications**: Alerts for new critical issues.

## Non-Functional Requirements
- Scale: support 100k+ images.
- Latency: <2s for common filters.
- Security: RBAC, audit logs.

## Data Model
- Image: {repo, tag, digest, lastScan, riskScore}
- Finding: {CVE, severity, package, installedVersion, fixedIn, status}

## Integrations
- Container registries: DockerHub, ECR, GCR, ACR.
- Vulnerability scanners (input adapters).

## Analytics
- Track filter usage, exports, and remediation actions.

## Out of Scope
- Auto-patching, runtime blocking (future versions).

## Release Plan & Risks
- Phased rollout: Dashboard → Image List → Details & Actions.
- Risks: registry authentication, noisy false positives.
