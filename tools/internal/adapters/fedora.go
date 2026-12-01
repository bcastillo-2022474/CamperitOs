package adapters

// Derivatives (Asahi Remix, Nobara...) are covered because they declare ID_LIKE=fedora.
func init() {
	Register(NewPackageManager("fedora", []string{"fedora"}, []string{"sudo", "dnf", "install", "-y"}, nil))
}
