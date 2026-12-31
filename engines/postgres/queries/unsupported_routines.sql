SELECT n.nspname,
       routine.proname,
       CASE routine.prokind
         WHEN 'f' THEN 'function'
         WHEN 'p' THEN 'procedure'
         WHEN 'a' THEN 'aggregate'
         WHEN 'w' THEN 'window function'
         ELSE 'routine'
       END AS kind,
       pg_catalog.pg_get_function_identity_arguments(routine.oid) AS arguments
FROM pg_catalog.pg_proc AS routine
JOIN pg_catalog.pg_namespace AS n ON n.oid = routine.pronamespace
WHERE n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
  AND n.nspname !~ '^pg_(temp|toast_temp)_'
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS extension_dep
    WHERE extension_dep.classid = 'pg_catalog.pg_proc'::regclass
      AND extension_dep.objid = routine.oid
      AND extension_dep.deptype = 'e'
  )
ORDER BY n.nspname, routine.proname, routine.oid
