# Agregar soporte para tu distro

1. Crea `tools/internal/adapters/<tu_distro>.go`, por ejemplo para openSUSE:

   ```go
   package adapters

   func init() {
       Register(NewPackageManager(
           "suse",
           []string{"opensuse-tumbleweed", "suse"},       // valores de ID / ID_LIKE en /etc/os-release
           []string{"sudo", "zypper", "install", "-y"},
           nil,                                           // mapa requisito->paquete, solo si el nombre difiere
       ))
   }
   ```

2. Agrega un caso a la tabla `distros` en `adapters_test.go` con tu `/etc/os-release`. Tu adaptador pasa solo la suite de contrato (`internal/ports/CONTRACTS.md`).
3. Corre `just test-devsetup`.

No hace falta registrar nada más. Si tu distro no usa un gestor de paquetes de línea de comandos,
implementa la interfaz `ports.Adapter` a mano.
