# 📚 CLI Reference

## bering

Bering — declarative database schema management

### Synopsis

Bering manages database schemas as code.

It inspects live databases, compares them with HCL schema definitions and
plans or applies migrations. PostgreSQL is the first supported engine.

```
bering [flags]
```

### Options

```
  -h, --help   help for bering
```

### SEE ALSO

* [bering schema](#bering-schema)	 - Validate, format and inspect database schemas
* [bering version](#bering-version)	 - Print version information


---

## bering help

Help about any command

### Synopsis

Help provides help for any command in the application.
Simply type bering help [path to command] for full details.

```
bering help [command] [flags]
```

### Options

```
  -h, --help   help for help
```

### SEE ALSO

* [bering](#bering)	 - Bering — declarative database schema management


---

## bering schema

Validate, format and inspect database schemas

```
bering schema [flags]
```

### Options

```
  -h, --help   help for schema
```

### SEE ALSO

* [bering](#bering)	 - Bering — declarative database schema management
* [bering schema format](#bering-schema-format)	 - Validate and canonically format schema files
* [bering schema inspect](#bering-schema-inspect)	 - Inspect a database and render canonical Bering HCL


---

## bering schema format

Validate and canonically format schema files

### Synopsis

Validate schema files and rewrite them in canonical Bering HCL format.

Directories contribute their immediate .hcl and .pg.hcl files in lexical
order. With no paths, the current directory is used.

```
bering schema format [paths...] [flags]
```

### Options

```
      --check             Report unformatted files without writing changes
  -h, --help              help for format
      --var stringArray   Override a declared variable as name=value (repeatable)
```

### SEE ALSO

* [bering schema](#bering-schema)	 - Validate, format and inspect database schemas


---

## bering schema help

Help about any command

### Synopsis

Help provides help for any command in the application.
Simply type schema help [path to command] for full details.

```
bering schema help [command] [flags]
```

### Options

```
  -h, --help   help for help
```

### SEE ALSO

* [bering schema](#bering-schema)	 - Validate, format and inspect database schemas


---

## bering schema inspect

Inspect a database and render canonical Bering HCL

### Synopsis

Inspect a PostgreSQL database read-only and render canonical Bering HCL v1.

The connection URL must use the postgres:// or postgresql:// scheme.
Unsupported managed objects fail closed without writing HCL, and credentials
in URLs and diagnostics are redacted.

```
bering schema inspect [flags]
```

### Options

```
  -h, --help            help for inspect
      --output string   Write canonical HCL to a file atomically
      --url string      PostgreSQL connection URL
```

### SEE ALSO

* [bering schema](#bering-schema)	 - Validate, format and inspect database schemas


---

## bering version

Print version information

```
bering version [flags]
```

### Options

```
  -h, --help   help for version
```

### SEE ALSO

* [bering](#bering)	 - Bering — declarative database schema management

