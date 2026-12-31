SELECT n.nspname,
       c.relname,
       COALESCE(pg_catalog.obj_description(c.oid, 'pg_class'), '')
FROM pg_catalog.pg_class AS c
JOIN pg_catalog.pg_namespace AS n ON n.oid = c.relnamespace
WHERE c.relkind = 'r'
  AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
  AND n.nspname !~ '^pg_(temp|toast_temp)_'
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS extension_dep
    WHERE extension_dep.classid = 'pg_catalog.pg_class'::regclass
      AND extension_dep.objid = c.oid
      AND extension_dep.deptype = 'e'
  )
ORDER BY n.nspname, c.relname
