SELECT n.nspname,
       c.relname,
       idx.relname,
       i.indisunique,
       am.amname,
       ARRAY(
         SELECT COALESCE(a.attname, '')
         FROM unnest(i.indkey::int2[]) WITH ORDINALITY AS key_column(attnum, ordinal)
         LEFT JOIN pg_catalog.pg_attribute AS a
           ON a.attrelid = i.indrelid AND a.attnum = key_column.attnum
         WHERE key_column.ordinal <= i.indnkeyatts
         ORDER BY key_column.ordinal
       ) AS entry_columns,
       ARRAY(
         SELECT CASE WHEN key_column.attnum = 0
                     THEN pg_catalog.pg_get_indexdef(idx.oid, key_column.ordinal::int, true)
                     ELSE '' END
         FROM unnest(i.indkey::int2[]) WITH ORDINALITY AS key_column(attnum, ordinal)
         WHERE key_column.ordinal <= i.indnkeyatts
         ORDER BY key_column.ordinal
       ) AS entry_expressions,
       ARRAY(
         SELECT opclass.opcname
         FROM unnest(i.indclass::oid[]) WITH ORDINALITY AS class_entry(opclass_oid, ordinal)
         JOIN pg_catalog.pg_opclass AS opclass ON opclass.oid = class_entry.opclass_oid
         WHERE class_entry.ordinal <= i.indnkeyatts
         ORDER BY class_entry.ordinal
       ) AS entry_opclasses,
       ARRAY(
         SELECT CASE WHEN (option_entry.indoption & 1) = 1 THEN 'desc' ELSE 'asc' END
         FROM unnest(i.indoption::int2[]) WITH ORDINALITY AS option_entry(indoption, ordinal)
         WHERE option_entry.ordinal <= i.indnkeyatts
         ORDER BY option_entry.ordinal
       ) AS entry_orders,
       ARRAY(
         SELECT CASE WHEN (option_entry.indoption & 2) = 2 THEN 'first' ELSE 'last' END
         FROM unnest(i.indoption::int2[]) WITH ORDINALITY AS option_entry(indoption, ordinal)
         WHERE option_entry.ordinal <= i.indnkeyatts
         ORDER BY option_entry.ordinal
       ) AS entry_nulls,
       ARRAY(
         SELECT a.attname
         FROM unnest(i.indkey::int2[]) WITH ORDINALITY AS key_column(attnum, ordinal)
         JOIN pg_catalog.pg_attribute AS a
           ON a.attrelid = i.indrelid AND a.attnum = key_column.attnum
         WHERE key_column.ordinal > i.indnkeyatts
         ORDER BY key_column.ordinal
       ) AS include_columns,
       COALESCE(pg_catalog.pg_get_expr(i.indpred, i.indrelid), ''),
       COALESCE(pg_catalog.obj_description(idx.oid, 'pg_class'), '')
FROM pg_catalog.pg_index AS i
JOIN pg_catalog.pg_class AS idx ON idx.oid = i.indexrelid
JOIN pg_catalog.pg_class AS c ON c.oid = i.indrelid
JOIN pg_catalog.pg_namespace AS n ON n.oid = c.relnamespace
JOIN pg_catalog.pg_am AS am ON am.oid = idx.relam
WHERE c.relkind = 'r'
  AND idx.relkind = 'i'
  AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
  AND n.nspname !~ '^pg_(temp|toast_temp)_'
  AND NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_constraint AS con WHERE con.conindid = i.indexrelid
  )
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS extension_dep
    WHERE extension_dep.classid = 'pg_catalog.pg_class'::regclass
      AND extension_dep.objid = c.oid
      AND extension_dep.deptype = 'e'
  )
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS extension_dep
    WHERE extension_dep.classid = 'pg_catalog.pg_class'::regclass
      AND extension_dep.objid = idx.oid
      AND extension_dep.deptype = 'e'
  )
ORDER BY n.nspname, c.relname, idx.relname
