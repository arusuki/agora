#!/bin/sh
# Package dependency allowlist. Dependencies point inward only:
# cmd -> internal/cli -> adapters (internal/config for the configuration
# file, internal/client for the server's HTTP API, internal/server for
# serving it, internal/store for the database, internal/harness for
# delivering a room's messages into agents' harnesses, internal/daemon for
# the daemon's socket and the deliveries that it keeps) -> logic
# (internal/post, internal/explore, which works a board's explore map out of
# posts and marks, and internal/room, which works out what a room's members
# are sent). The server reaches the database only through the interface that
# it declares, which the command line fills with internal/store, so its HTTP
# code never touches SQL, and the store never touches HTTP.
set -eu

module=$(go list -m)

violations=$(go list -f '{{.ImportPath}} {{join .Imports " "}}' ./... | while read -r pkg imports; do
	rel=${pkg#"$module"/}
	for imp in $imports; do
		case $imp in
		net/http | net/http/*)
			case $rel in
			internal/server | internal/client) ;;
			*) echo "$rel imports $imp: only internal/server serves HTTP and only internal/client calls it" ;;
			esac ;;
		database/sql | database/sql/* | modernc.org/*)
			case $rel in
			internal/store) ;;
			*) echo "$rel imports $imp: only internal/store talks to the database" ;;
			esac ;;
		"$module"/cmd/*)
			echo "$rel imports $imp: nothing imports commands" ;;
		esac
		case $rel in
		internal/server)
			case $imp in
			"$module"/internal/store | "$module"/internal/cli | "$module"/internal/client | "$module"/internal/config)
				echo "$rel imports $imp: the server reaches the board only through the interface it declares, which the command line fills" ;;
			"$module"/internal/harness | "$module"/internal/daemon)
				echo "$rel imports $imp: only the command line delivers messages into harnesses" ;;
			os | os/* | path/filepath)
				echo "$rel imports $imp: the server doesn't touch files; its pages and styles are embedded" ;;
			esac ;;
		internal/client)
			case $imp in
			"$module"/internal/store | "$module"/internal/server | "$module"/internal/cli | "$module"/internal/config | "$module"/internal/explore | "$module"/internal/room | "$module"/internal/harness | "$module"/internal/daemon)
				echo "$rel imports $imp: the client knows only the HTTP API and the shapes in internal/post" ;;
			esac ;;
		internal/store)
			case $imp in
			"$module"/internal/server | "$module"/internal/client | "$module"/internal/cli | "$module"/internal/config | "$module"/internal/explore | "$module"/internal/room | "$module"/internal/harness | "$module"/internal/daemon)
				echo "$rel imports $imp: the store knows only the schema and internal/post" ;;
			esac ;;
		internal/config)
			case $imp in
			"$module"/internal/server | "$module"/internal/client | "$module"/internal/cli | "$module"/internal/store | "$module"/internal/explore | "$module"/internal/room | "$module"/internal/harness | "$module"/internal/daemon)
				echo "$rel imports $imp: the configuration knows only its file and internal/post" ;;
			esac ;;
		internal/explore)
			case $imp in
			"$module"/internal/post) ;;
			os | os/* | io/fs | path/filepath | net | net/* | "$module"/*)
				echo "$rel imports $imp: the explore map is worked out of the shapes in internal/post alone, without files, network, or the database" ;;
			esac ;;
		internal/room)
			case $imp in
			"$module"/internal/post) ;;
			os | os/* | io/fs | path/filepath | net | net/* | "$module"/*)
				echo "$rel imports $imp: what a room's members are sent is worked out of the shapes in internal/post alone, without files, network, or the database" ;;
			esac ;;
		internal/harness)
			case $imp in
			"$module"/internal/post) ;;
			"$module"/*)
				echo "$rel imports $imp: delivery knows only harnesses and the shapes in internal/post; the command line hands it what to deliver" ;;
			esac ;;
		internal/daemon)
			case $imp in
			"$module"/internal/post) ;;
			"$module"/*)
				echo "$rel imports $imp: the daemon's package knows only its socket, its file, and the shapes in internal/post; the command line hands it how to deliver" ;;
			esac ;;
		internal/post)
			case $imp in
			os | os/* | io/fs | path/filepath | net | net/* | "$module"/*)
				echo "$rel imports $imp: logic packages are pure, without files, network, or internal dependencies" ;;
			esac ;;
		esac
	done
done)

if [ -n "$violations" ]; then
	echo "$violations" | sed 's/^/depcheck: /' >&2
	echo "depcheck: see scripts/depcheck.sh for the allowed directions" >&2
	exit 1
fi
