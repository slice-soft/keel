# Records the demo GIF of the README. From the repository root:
#   vhs scripts/demo.tape
# Needs the released keel, Air and sqlite3 on PATH, and port 7331 free.
# The project is created in a temporary home, so no remembered answer shows up.

Output .github/assets/demo.gif

Set Shell bash
Set Width 1300
Set Height 720
Set FontSize 18
Set Padding 28
Set Theme "GitHub Dark"
Set TypingSpeed 45ms
Set Framerate 15
Set WaitTimeout 20s

Env KEEL_TELEMETRY "off"
Env GIT_AUTHOR_NAME "Keel demo"
Env GIT_AUTHOR_EMAIL "demo@example.com"
Env GIT_COMMITTER_NAME "Keel demo"
Env GIT_COMMITTER_EMAIL "demo@example.com"

Hide
Type "export GOMODCACHE=$(go env GOMODCACHE) GOCACHE=$(go env GOCACHE) HOME=$(mktemp -d) && cd && clear"
Enter
Sleep 500ms
Show

Type "keel new my-app"
Enter
Wait+Screen /Where will the code live/
Sleep 600ms
Type "acme"
Sleep 700ms
Enter
Wait+Screen /Next steps/
Sleep 1800ms

Hide
Type "clear"
Enter
Show
Type "cd my-app && keel add gorm"
Enter
Wait+Screen /installed successfully/
Sleep 1500ms

Hide
Type "clear"
Enter
Show
Type "keel generate module products --gorm"
Enter
Wait+Screen /generated successfully/
Sleep 1800ms

Hide
Type "clear"
Enter
Show
Type "sqlite3 app.db < db/schema/products.sql"
Enter
Sleep 400ms
Type "keel run dev"
Enter
Wait+Screen /Port +: 7331/
Sleep 3500ms

Hide
Ctrl+C
Sleep 1s
