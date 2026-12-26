# Domain Modeling Config

- **Docs root:** `docs/`
- **Glossary:** `docs/glossary.md`

## Decision tree

1. Is it the meaning of a canonical term? → `docs/glossary.md`
2. Is it a business rule, lifecycle or process? → `docs/<concept>.md`, one file per concept. Create it when the first durable fact is settled.
3. Is it an implementation detail? → Not a domain doc. It belongs in the specs or the code.

## File structure

```
docs/
├── glossary.md      # canonical terms only
└── <concept>.md     # one concept, lifecycle or process per file
```
