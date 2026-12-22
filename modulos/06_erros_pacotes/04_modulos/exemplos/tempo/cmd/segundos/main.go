// O programa segundos mostra quantos segundos ha em alguns periodos.
package main

import (
	"fmt"

	"exemplo.com/tempo/internal/formato"
)

func main() {
	for _, s := range []int{60, 3600, 86400} {
		fmt.Println(s, "segundos sao", formato.Relogio(s))
	}
}
