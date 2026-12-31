SELECT n.nspname,
       type.typname,
       CASE type.typtype
         WHEN 'd' THEN 'domain'
         WHEN 'c' THEN 'composite type'
         WHEN 'r' THEN 'range type'
         WHEN 'm' THEN 'multirange type'
         ELSE 'type'
       END AS kind
FROM pg_catalog.pg_type AS type
JOIN pg_catalog.pg_namespace AS n ON n.oid = type.typnamespace
LEFT JOIN pg_catalog.pg_class AS type_class ON type_class.oid = type.typrelid
WHERE n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
  AND n.nspname !~ '^pg_(temp|toast_temp)_'
  AND type.typtype IN ('d', 'c', 'r', 'm')
  AND (type.typtype <> 'c' OR type_class.relkind = 'c')
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS extension_dep
    WHERE extension_dep.classid = 'pg_catalog.pg_type'::regclass
      AND extension_dep.objid = type.oid
      AND extension_dep.deptype = 'e'
  )
ORDER BY n.nspname, type.typname
