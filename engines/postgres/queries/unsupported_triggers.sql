SELECT n.nspname,
       c.relname,
       trigger.tgname
FROM pg_catalog.pg_trigger AS trigger
JOIN pg_catalog.pg_class AS c ON c.oid = trigger.tgrelid
JOIN pg_catalog.pg_namespace AS n ON n.oid = c.relnamespace
WHERE NOT trigger.tgisinternal
  AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
  AND n.nspname !~ '^pg_(temp|toast_temp)_'
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS extension_dep
    WHERE extension_dep.classid = 'pg_catalog.pg_class'::regclass
      AND extension_dep.objid = c.oid
      AND extension_dep.deptype = 'e'
  )
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS trigger_dep
    WHERE trigger_dep.classid = 'pg_catalog.pg_trigger'::regclass
      AND trigger_dep.objid = trigger.oid
      AND trigger_dep.deptype = 'e'
  )
ORDER BY n.nspname, c.relname, trigger.tgname
