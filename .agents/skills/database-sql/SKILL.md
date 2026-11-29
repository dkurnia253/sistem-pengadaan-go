---
name: Database SQL & Postgres
description: PostgreSQL query patterns, index optimization, JSONB hygiene, and safe migrations.
requires: postgresql
---

# PostgreSQL & Data Modeling Guidelines

## Core Principles
1. **Explicit Column Selection**: Always name columns in `SELECT` statements (`SELECT id, title, created_at`). Never use `SELECT *` in application queries.
2. **Parameterized Queries**: Always use positional parameters (`$1, $2`) to prevent SQL injection at trust boundaries.
3. **Foreign Keys & Cascading**: Enforce referential integrity in schema constraints (`ON DELETE CASCADE` or `ON DELETE RESTRICT`) rather than relying purely on application-layer logic.
4. **Index Discipline**:
   - Add indexes on columns used in `WHERE` filters, `JOIN` conditions, and `ORDER BY` clauses (e.g. `CREATE INDEX idx_projects_user_id ON projects(user_id)`).
   - Use partial or compound indexes when query patterns strictly warrant it.
5. **JSONB Hygiene**: Store flexible metadata in `JSONB`, but keep core relational identifiers (`user_id`, `status`, `created_at`) as typed first-class columns for fast indexing and constraints.
