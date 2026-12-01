package adapters

// Manjaro, EndeavourOS, CachyOS... declare ID_LIKE=arch.
func init() {
	Register(NewPackageManager("arch", []string{"arch"}, []string{"sudo", "pacman", "-S", "--needed", "--noconfirm"}, nil))
}
