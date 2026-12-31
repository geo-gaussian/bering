DROP EVENT TRIGGER IF EXISTS bering_ddl_audit;
DROP EXTENSION IF EXISTS postgis CASCADE;
DROP EXTENSION IF EXISTS hstore CASCADE;
DROP SCHEMA IF EXISTS bering_app CASCADE;
DROP SCHEMA IF EXISTS bering_ext CASCADE;
DROP SCHEMA IF EXISTS bering_unsupported CASCADE;
DROP SCHEMA IF EXISTS bering_spatial CASCADE;
DROP SCHEMA IF EXISTS tiger CASCADE;
DROP SCHEMA IF EXISTS tiger_data CASCADE;
DROP SCHEMA IF EXISTS topology CASCADE;
DROP SCHEMA IF EXISTS public CASCADE;
CREATE SCHEMA public;
CREATE SCHEMA bering_ext;
COMMENT ON SCHEMA public IS 'Public schema';
COMMENT ON SCHEMA bering_ext IS 'Extension schema';

CREATE EXTENSION hstore WITH SCHEMA public;
COMMENT ON EXTENSION hstore IS 'Key-value store';

CREATE SEQUENCE public.explicit_seq
    AS integer
    INCREMENT BY 5
    MINVALUE 10
    MAXVALUE 1000
    START WITH 15
    CACHE 3
    CYCLE;
COMMENT ON SEQUENCE public.explicit_seq IS 'Explicit cyclic sequence';

CREATE SEQUENCE bering_ext.ext_seq
    AS smallint
    INCREMENT BY 3
    MINVALUE 4
    MAXVALUE 100
    START WITH 7
    CACHE 2;
COMMENT ON SEQUENCE bering_ext.ext_seq IS 'Extension schema sequence';

CREATE SEQUENCE public.owned_seq
    AS bigint
    INCREMENT BY 10
    MINVALUE 5
    MAXVALUE 5000
    START WITH 50
    CACHE 4;

CREATE TABLE public.widgets (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    old_id serial NOT NULL,
    owner_id bigint NOT NULL,
    attributes hstore
);
ALTER SEQUENCE public.owned_seq OWNED BY public.widgets.owner_id;
