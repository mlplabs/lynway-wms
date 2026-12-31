# printtemplate — каталог шаблонов печати WMS

Пакет хранит текущие JSON-шаблоны печати. Источник истины — база данных WMS;
локальные файлы агента могут использоваться только как кэш/fallback.

Истории версий нет: изменение шаблона перезаписывает его текущее состояние.
Воспроизводимость уже созданных заданий печати обеспечивается снимком шаблона
внутри задания (шаг очереди печати).

## Модель

- `Template` — идентификатор, имя, `print_type`, JSON-тело, физический носитель
  (`media_kind`, `width_mm`, `height_mm`) и служебные поля автора/времени.
- `PrintType` принадлежит `printcfg`: `cell.label`, `item.label`,
  `container.label`, `employee.badge`, `document.a4`.
- Носитель не задаётся отдельно: для этикеток он берётся из `width_mm`/`height_mm`
  JSON-шаблона, для A4 — из ориентации (`P` → 210×297, `L` → 297×210).
- Каталог не хранит «шаблон по умолчанию». Привязка типов печати к шаблонам
  задаётся обычными наследуемыми настройками `workconfig`:
  `print.template.<print_type>`.

## Сервис

- `List` / `Get` / `Create` / `Update` / `Delete` — CRUD текущих шаблонов.
- `Preview(printType, body)` — серверная валидация JSON через `pkg/template`
  и схематичный SVG-макет для редактора.
- `Update` полностью перезаписывает имя, тип, тело и метаданные носителя.
- `Delete` удаляет шаблон; настройки, ссылающиеся на него, не подменяются молча.

## Адаптер для printcfg

`NewCatalog(service)` реализует `printcfg.TemplateCatalog` и отдаёт минимальные
метаданные шаблона для подбора параметров печати. Отсутствующий шаблон
преобразуется в `printcfg.ErrTemplateNotFound`.

## Хранилище и инициализация

- PostgreSQL-хранилище: `internal/repository/printtemplate`.
- Таблица `print_templates` создаётся миграцией `00011_print_templates`.
- Миграция один раз добавляет системные шаблоны по умолчанию и базовые ключи
  `print.template.<print_type>` в `workconfig_base`. Существующие значения
  администратора не перезаписываются; после миграции приложение не восстанавливает
  удалённые или изменённые шаблоны.

## HTTP API

Под JWT/zero-config авторизацией:

- `GET /api/v1/print-templates` — список;
- `GET /api/v1/print-templates/{id}` — шаблон;
- `POST /api/v1/print-templates` — создание;
- `PATCH /api/v1/print-templates/{id}` — перезапись;
- `DELETE /api/v1/print-templates/{id}` — удаление;
- `POST /api/v1/print-templates/preview` — проверка JSON и SVG-предпросмотр.
