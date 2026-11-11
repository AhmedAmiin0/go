// Package views holds the application's views, which are templ components.
// Run go generate ./... after you change a .templ file, or npm run dev,
// which regenerates them as you save.
package views

// Views generate from the project's root, as npm run dev does, so both
// write the same files.
//go:generate go tool templ generate -path ../..
