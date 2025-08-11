package datastore

// Store defines the interface for saving and retrieving short URL mappings.
type Store interface {
	// Save persists a mapping from code to original URL.
	Save(code, url string) error
	// Get retrieves the original URL for a given code.
	Get(code string) (string, error)
}
