SELECT n.nspname,
       c.relname,
       CASE
         WHEN c.relkind = 'v' THEN 'view'
         WHEN c.relkind = 'm' THEN 'materialised view'
         WHEN c.relkind = 'f' THEN 'foreign table'
         WHEN c.relkind = 'p' THEN 'partitioned table'
         WHEN c.relispartition THEN 'partition'
         WHEN c.relkind NOT IN ('r', 'S', 'i', 'c') THEN 'relation'
         ELSE 'row-level security table'
       END AS kind
FROM pg_catalog.pg_class AS c
JOIN pg_catalog.pg_namespace AS n ON n.oid = c.relnamespace
WHERE n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
  AND n.nspname !~ '^pg_(temp|toast_temp)_'
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS extension_dep
    WHERE extension_dep.classid = 'pg_catalog.pg_class'::regclass
      AND extension_dep.objid = c.oid
      AND extension_dep.deptype = 'e'
  )
  AND (
    c.relkind IN ('v', 'm', 'f', 'p')
    OR c.relispartition
    OR c.relkind NOT IN ('r', 'S', 'i', 'c')
    OR (c.relkind = 'r' AND (c.relrowsecurity OR c.relforcerowsecurity))
  )
ORDER BY n.nspname, c.relname
