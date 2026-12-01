package adapters

// Mint, Pop!_OS and Ubuntu on WSL declare ID_LIKE=ubuntu/debian.
func init() {
	Register(NewPackageManager("debian", []string{"debian", "ubuntu"}, []string{"sudo", "apt-get", "install", "-y"}, nil))
}
