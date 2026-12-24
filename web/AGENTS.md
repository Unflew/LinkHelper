<!-- BEGIN:nextjs-agent-rules -->

## This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->

## Проверка изменений фронтенда

- После каждого изменения фронтенда визуально проверь затронутые страницы и состояния в браузере на нескольких разрешениях: мобильном, планшетном и десктопном. Убедись, что вёрстка не сломана, элементы не перекрываются и нет неожиданной горизонтальной прокрутки.
- После визуальной проверки примени установленный скил `ui-ux-pro-max` для оценки изменённого интерфейса с точки зрения UX. Исправь обнаруженные проблемы в рамках задачи или явно сообщи о них пользователю.
- Для изменений фронтенда добавляй или обновляй Playwright-тесты, проверяющие затронутое поведение и важные пользовательские сценарии. Храни их отдельно от кода приложения в `web/tests/e2e/`, чтобы их можно было повторно запускать для проверки регрессий. Запусти соответствующие тесты; если проверку выполнить невозможно, укажи причину в итоговом сообщении.
- В итоговом сообщении укажи, какие разрешения и сценарии проверены, результат UX-проверки и результат запуска Playwright-тестов. Если какая-либо проверка невозможна, явно укажи это и причину.
