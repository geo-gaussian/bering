SELECT n.nspname,
       sequence_class.relname,
       COALESCE(pg_catalog.obj_description(sequence_class.oid, 'pg_class'), ''),
       pg_catalog.format_type(sequence_data.seqtypid, NULL),
       sequence_data.seqstart,
       sequence_data.seqincrement,
       sequence_data.seqmin,
       sequence_data.seqmax,
       sequence_data.seqcache,
       sequence_data.seqcycle,
       COALESCE(owner_ns.nspname, ''),
       COALESCE(owner_table.relname, ''),
       COALESCE(owner_column.attname, '')
FROM pg_catalog.pg_class AS sequence_class
JOIN pg_catalog.pg_namespace AS n ON n.oid = sequence_class.relnamespace
JOIN pg_catalog.pg_sequence AS sequence_data ON sequence_data.seqrelid = sequence_class.oid
LEFT JOIN pg_catalog.pg_depend AS owner_dep
  ON owner_dep.classid = 'pg_catalog.pg_class'::regclass
 AND owner_dep.objid = sequence_class.oid
 AND owner_dep.refclassid = 'pg_catalog.pg_class'::regclass
 AND owner_dep.refobjsubid > 0
 AND owner_dep.deptype IN ('a', 'i')
LEFT JOIN pg_catalog.pg_class AS owner_table ON owner_table.oid = owner_dep.refobjid
LEFT JOIN pg_catalog.pg_namespace AS owner_ns ON owner_ns.oid = owner_table.relnamespace
LEFT JOIN pg_catalog.pg_attribute AS owner_column
  ON owner_column.attrelid = owner_dep.refobjid
 AND owner_column.attnum = owner_dep.refobjsubid
WHERE sequence_class.relkind = 'S'
  AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
  AND n.nspname !~ '^pg_(temp|toast_temp)_'
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS extension_dep
    WHERE extension_dep.classid = 'pg_catalog.pg_class'::regclass
      AND extension_dep.objid = sequence_class.oid
      AND extension_dep.deptype = 'e'
  )
ORDER BY n.nspname, sequence_class.relname
