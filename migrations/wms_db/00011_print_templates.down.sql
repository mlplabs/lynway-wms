UPDATE public.workconfig_base
SET values = values
    - 'print.template.cell.label'
    - 'print.template.item.label'
    - 'print.template.container.label'
    - 'print.template.employee.badge'
    - 'print.template.document.a4',
    updated_at = now()
WHERE id = 1;

DROP TABLE IF EXISTS public.print_templates;
