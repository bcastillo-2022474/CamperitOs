# Contratos de los puertos

Un puerto es una promesa. Cualquier implementación (la real, un fake de pruebas, un adaptador de la
comunidad) debe cumplirla, y la suite compartida en `porttest/` lo verifica. Si cambias una promesa,
cambia aquí y en `porttest/` en el mismo commit.

## `Host`: la máquina

| Promesa | Por qué importa |
| --- | --- |
| `HasCommand` distingue comandos que existen de los que no | decide qué hay que instalar |
| `OSRelease` nunca devuelve `nil` (si no se puede leer, mapa vacío) | el núcleo y los adaptadores lo indexan sin revisar |
| `Env` devuelve el valor de una variable definida y `""` para una no definida | detecta Wayland y WSL |
| `Run` devuelve el código de salida real: `0` en éxito, distinto de `0` si falla o el comando no existe | el núcleo decide continuar o abortar con eso |
| `Run` con un comando vacío devuelve distinto de `0` y **no** entra en pánico | la prueba encontró este bug en la implementación real |

La implementación real (`host.Real`) y el fake (`porttest.Fake`) pasan **la misma** suite. Así el fake no
puede mentir: si se aleja del comportamiento real, la suite lo delata.

## `Adapter`: una familia de distros

| Promesa | Por qué importa |
| --- | --- |
| `Name` no está vacío y es único | se usa en `--adapter` y en los mensajes |
| `Matches` no entra en pánico, ni con un os-release `nil` o vacío | la detección prueba todos los adaptadores |
| `PackageFor` devuelve un nombre no vacío y estable para cada requisito | el comando de instalación depende de ello |
| `InstallCommand` devuelve `nil` (modo manual) o un comando no vacío que contiene todos los paquetes, en orden | es lo que se ejecuta con `sudo` |
| `InstallCommand` no modifica sus argumentos ni comparte memoria entre llamadas | evita bugs sutiles al reutilizar el resultado |

Todo adaptador registrado pasa esta suite automáticamente (`adapters_test.go`), incluido el que agregues.

## ¿Y si la suite está mal?

La suite también se prueba: `porttest_test.go` le da implementaciones rotas a propósito y exige que cada
una sea detectada. Una suite que nunca falla no prueba nada.
