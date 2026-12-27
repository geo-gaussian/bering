# Report lines longer than the configured limit.
#
# Usage: awk -v limit=120 -f line-lengths.awk < file-list
BEGIN {
	limit = limit + 0
	checked = 0
	fail = 0
}
{
	path = $0
	if (path == "") {
		next
	}
	checked++
	line_number = 0
	while ((getline content < path) > 0) {
		line_number++
		if (length(content) > limit) {
			printf "FAIL %s:%d: %d characters (limit %d)\n", path, line_number, length(content), limit
			fail = 1
		}
	}
	close(path)
}
END {
	if (fail) {
		print "Line-length check failed: keep lines within the configured limit." > "/dev/stderr"
		exit 1
	}
	printf "PASS: %d files checked within %d-character limit.\n", checked, limit
}
