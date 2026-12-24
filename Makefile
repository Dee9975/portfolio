.PHONY: generate css run dev build clean

generate:
	go tool templ generate

css:
	npm run css

run: generate css
	go run .

# Live reload: templ proxy on :7331 reloads the browser; sass watches styles.
dev:
	npx sass --watch web/scss/main.scss web/static/css/main.css & \
	go tool templ generate --watch --proxy="http://localhost:8080" --cmd="go run ."

build: generate css
	go build -o bin/portfolio .

clean:
	rm -rf bin web/static/css/main.css
