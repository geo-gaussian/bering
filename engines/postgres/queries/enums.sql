SELECT n.nspname,
       t.typname,
       COALESCE(pg_catalog.obj_description(t.oid, 'pg_type'), ''),
       ARRAY(
         SELECT e.enumlabel
         FROM pg_catalog.pg_enum AS e
         WHERE e.enumtypid = t.oid
         ORDER BY e.enumsortorder
       )
FROM pg_catalog.pg_type AS t
JOIN pg_catalog.pg_namespace AS n ON n.oid = t.typnamespace
WHERE t.typtype = 'e'
  AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
  AND n.nspname !~ '^pg_(temp|toast_temp)_'
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS extension_dep
    WHERE extension_dep.classid = 'pg_type'::regclass
      AND extension_dep.objid = t.oid
      AND extension_dep.deptype = 'e'
  )
ORDER BY n.nspname, t.typname
