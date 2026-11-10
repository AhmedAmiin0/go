module app

go 1.27

// npm installs packages that ship Go code of their own.
ignore ./node_modules

require github.com/laravel/go-framework v0.1.0

require (
	github.com/gabriel-vasile/mimetype v1.4.16 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/rs/cors v1.11.1 // indirect
)

replace github.com/laravel/go-framework => ../go-framework
