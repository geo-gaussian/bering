BEGIN { inside_raw = 0; start = 0; raw = "" }
{
	line = $0
	count = 0
	rest = line
	while ((index_at = index(rest, "`")) > 0) {
		count++
		rest = substr(rest, index_at + 1)
	}
	if (!inside_raw) {
		if (count % 2 == 1) {
			inside_raw = 1
			start = NR
			index_at = index(line, "`")
			raw = substr(line, index_at + 1)
		}
		next
	}
	if (count % 2 == 1) {
		index_at = index(line, "`")
		raw = raw "\n" substr(line, 1, index_at - 1)
		check_raw(f, start, raw)
		inside_raw = 0
		raw = ""
		next
	}
	raw = raw "\n" line
}
BEGIN {
	build_pattern = "^[[:space:]]*(#!|FROM[[:space:]]|RUN[[:space:]]|COPY[[:space:]]|ADD[[:space:]]|"
	build_pattern = build_pattern "ENV[[:space:]]|EXPOSE[[:space:]]|WORKDIR[[:space:]]|USER[[:space:]]|"
	build_pattern = build_pattern "SHELL[[:space:]]|LABEL[[:space:]]|MAINTAINER[[:space:]]|ENTRYPOINT[[:space:]]|"
	build_pattern = build_pattern "CMD[[:space:]]|VOLUME[[:space:]]|STOPSIGNAL[[:space:]]|HEALTHCHECK[[:space:]]|"
	build_pattern = build_pattern "ARG[[:space:]]|ONBUILD[[:space:]]|set -e[[:space:]]*$|exec[[:space:]]|"
	build_pattern = build_pattern "\\/bin\\/|\\/usr\\/[^\\/]*\\/)"
}
function check_raw(file, line_number, content, parts, total, part, line) {
	if (content !~ /\n/) {
		return
	}
	total = split(content, parts, "\n")
	for (part = 1; part <= total; part++) {
		line = parts[part]
		if (line ~ build_pattern) {
			printf "FAIL: %s:%d: multi-line program/build text must live in a file (testdata or template)\n", file, line_number
			return
		}
	}
}
