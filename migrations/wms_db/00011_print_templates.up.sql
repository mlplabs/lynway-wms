-- Текущие шаблоны печати без истории версий.
-- Изменение шаблона перезаписывает его; воспроизводимость заданий печати
-- будет обеспечиваться снимком шаблона внутри самого задания.
CREATE TABLE public.print_templates (
    id          serial           PRIMARY KEY,
    name        text             NOT NULL CHECK (btrim(name) <> ''),
    print_type  varchar(64)      NOT NULL,
    body        jsonb            NOT NULL,
    media_kind  varchar(32)      NOT NULL,
    width_mm    double precision NOT NULL CHECK (width_mm > 0),
    height_mm   double precision NOT NULL CHECK (height_mm > 0),
    created_at  timestamptz      NOT NULL DEFAULT now(),
    updated_at  timestamptz      NOT NULL DEFAULT now(),
    created_by  integer,
    updated_by  integer
);

CREATE INDEX idx_print_templates_print_type ON public.print_templates (print_type);

COMMENT ON TABLE public.print_templates IS 'Текущие шаблоны печати (без истории версий)';
COMMENT ON COLUMN public.print_templates.print_type IS 'Внутренний тип печати: cell.label, item.label, container.label, employee.badge, document.a4';
COMMENT ON COLUMN public.print_templates.body IS 'JSON-шаблон печати';
COMMENT ON COLUMN public.print_templates.media_kind IS 'Вид носителя: label или document';
COMMENT ON COLUMN public.print_templates.width_mm IS 'Ширина носителя в миллиметрах';
COMMENT ON COLUMN public.print_templates.height_mm IS 'Высота носителя в миллиметрах';

-- Системные шаблоны по умолчанию. Они создаются один раз при миграции;
-- дальнейшее редактирование или удаление не перезаписывается приложением.
-- Привязка типов печати к этим шаблонам добавляется в базовый слой workconfig
-- как обычные наследуемые настройки print.template.<print_type>.
WITH inserted AS (
    INSERT INTO public.print_templates (name, print_type, body, media_kind, width_mm, height_mm)
    VALUES
        (
            'Ячейка 58x40', 'cell.label', $tpl$
            {
              "name": "Ячейка 58x40",
              "width_mm": 58,
              "height_mm": 40,
              "elements": [
                {"type": "rect", "x": 1, "y": 1, "w": 56, "h": 38},
                {"type": "text", "x": 3, "y": 3, "w": 52, "h": 8, "font_size": 10, "bold": true, "align": "C", "value": "{{.Title}}"},
                {"type": "barcode_128", "x": 3, "y": 14, "w": 52, "h": 16, "value": "{{.Code}}"},
                {"type": "text", "x": 3, "y": 32, "w": 52, "h": 5, "font_size": 8, "align": "C", "value": "{{.Code}}"}
              ]
            }
            $tpl$::jsonb,
            'label', 58, 40
        ),
        (
            'Товар 58x40', 'item.label', $tpl$
            {
              "name": "Товар 58x40",
              "width_mm": 58,
              "height_mm": 40,
              "elements": [
                {"type": "rect", "x": 1, "y": 1, "w": 56, "h": 38},
                {"type": "text", "x": 3, "y": 3, "w": 52, "h": 7, "font_size": 9, "bold": true, "value": "{{.Title}}"},
                {"type": "text", "x": 3, "y": 11, "w": 52, "h": 5, "font_size": 7, "value": "Арт: {{.Article}}"},
                {"type": "ean_13", "x": 3, "y": 18, "w": 52, "h": 16, "value": "{{.Barcode}}"},
                {"type": "text", "x": 3, "y": 35, "w": 52, "h": 4, "font_size": 7, "align": "C", "value": "{{.Barcode}}"}
              ]
            }
            $tpl$::jsonb,
            'label', 58, 40
        ),
        (
            'Контейнер 58x40', 'container.label', $tpl$
            {
              "name": "Контейнер 58x40",
              "width_mm": 58,
              "height_mm": 40,
              "elements": [
                {"type": "rect", "x": 1, "y": 1, "w": 56, "h": 38},
                {"type": "text", "x": 3, "y": 3, "w": 52, "h": 8, "font_size": 10, "bold": true, "align": "C", "value": "{{.Title}}"},
                {"type": "barcode_128", "x": 3, "y": 14, "w": 52, "h": 16, "value": "{{.Code}}"},
                {"type": "text", "x": 3, "y": 32, "w": 52, "h": 5, "font_size": 8, "align": "C", "value": "{{.Code}}"}
              ]
            }
            $tpl$::jsonb,
            'label', 58, 40
        ),
        (
            'Бейдж сотрудника 90x60', 'employee.badge', $tpl$
            {
              "name": "Бейдж сотрудника 90x60",
              "width_mm": 90,
              "height_mm": 60,
              "elements": [
                {"type": "rect", "x": 1, "y": 1, "w": 88, "h": 58},
                {"type": "text", "x": 5, "y": 5, "w": 80, "h": 12, "font_size": 14, "bold": true, "align": "C", "value": "{{.Title}}"},
                {"type": "text", "x": 5, "y": 20, "w": 80, "h": 8, "font_size": 10, "align": "C", "value": "{{.Name}}"},
                {"type": "qr", "x": 5, "y": 32, "w": 22, "h": 22, "value": "{{.Code}}"},
                {"type": "text", "x": 30, "y": 32, "w": 55, "h": 10, "font_size": 9, "value": "{{.Position}}"}
              ]
            }
            $tpl$::jsonb,
            'label', 90, 60
        ),
        (
            'Документ A4', 'document.a4', $tpl$
            {
              "name": "Документ A4",
              "orientation": "P",
              "elements": [
                {"type": "text", "x": 20, "y": 20, "w": 170, "h": 12, "font_size": 16, "bold": true, "value": "{{.Title}}"}
              ]
            }
            $tpl$::jsonb,
            'document', 210, 297
        )
    RETURNING id, print_type
)
UPDATE public.workconfig_base b
SET values = COALESCE(
        (SELECT jsonb_object_agg('print.template.' || print_type, to_jsonb(id)) FROM inserted),
        '{}'::jsonb
    ) || b.values,
    updated_at = now()
WHERE b.id = 1;
