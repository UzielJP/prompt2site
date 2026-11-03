# Prompts de trabajo para implementar PLAN.md

`PLAN.md` vive en la raíz de este repo (antes `PLAN (1).md` en la carpeta padre). Esta carpeta `prompts/` contiene los prompts listos para pegar de a uno en tu agente. No son parte del producto: el agente puede ignorarlos.

## Modo recomendado (hito por hito, vos revisás entre hitos)

1. Abrí el agente en la raíz del repo (donde está `PLAN.md`).
2. Pegá `00-prompt-comun.md` **una sola vez** al empezar la sesión y esperá la confirmación.
3. Pegá un prompt por hito: `01` → `06`. Al cierre de cada hito revisá el resumen y `docs/PROGRESS.md`, `docs/DECISIONS.md` y `docs/BLOCKERS.md`.
4. Al final, pegá `07-auditoria-final.md`.

## Modo todo seguido (sin revisión entre hitos)

- Pegá solo `08-arranque-completo.md` (el prompt de arranque de la sección 14 de `PLAN.md`, copiado tal cual).
- Los prompts `00`–`07` quedan como respaldo para retomar un hito puntual o hacer la auditoría.

## Notas

- Los hitos que tocan internet son H2 y H4. El prompt común ya exige tu aprobación antes de publicar nada; el prompt de H2 te pide además que esperes tu OK explícito.
- La sección 14 de `PLAN.md` tiene el prompt de arranque original por si querés verlo en contexto.
