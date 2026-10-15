// Package ui will hold the terminal views of Foul Papers (binder, corkboard,
// inspector, timeline, findings queue) built on the Charm modules
// (Bubble Tea, Bubbles, Lip Gloss).
//
// Keeping the Charm dependency inside this package means the story model
// and editorial logic stay testable without a terminal and the dependency
// stays contained. Nothing outside this package should import Charm.
package ui
