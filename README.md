# 🧮 Cotizador

CLI para generar cotizaciones automáticas de listas escolares usando fuzzy matching.

## Instalación

```bash
# Clonar y compilar
git clone <repo>
cd cotizgo
go build -o cotizador.exe ./cmd/cotizador
```

## Uso

### Generar cotización

```bash
# Desde archivo de lista
cotizador quote -i lista.txt

# Con archivo de salida específico
cotizador quote -i lista.txt -o mi_cotizacion.xlsx

# Sin modo interactivo (acepta todos los matches)
cotizador quote -i lista.txt --interactive=false
```

### Buscar en catálogo

```bash
# Buscar productos
cotizador catalog search "lapiz grafito"
cotizador catalog search "tijera"

# Info del catálogo
cotizador catalog info
```

### Opciones globales

```bash
# Usar catálogo diferente
cotizador --catalog ./otro_catalogo.xlsx quote -i lista.txt

# Cambiar umbral de match automático (default: 80)
cotizador --threshold 85 quote -i lista.txt
```

## Formato de lista

El cotizador espera un archivo de texto con un item por línea:

```
5 unidades de lápices grafitos.
2 gomas de borrar.
1 tijera punta roma.
12 lápices de colores.
```

**Soporta:**
- Cantidades numéricas al inicio de la línea
- Elimina palabras comunes ("unidades de", "paquete de", etc.)
- Normaliza acentos y mayúsculas

## Output

Genera un archivo Excel con:
- Item original
- Producto asignado
- Código
- Cantidad
- Precio unitario
- Total
- % de match

## Arquitectura

```
cotizador/
├── cmd/cotizador/     # CLI entry point
├── internal/
│   ├── catalog/       # Carga Excel, modelo de producto
│   ├── parser/        # Parsea listas de texto
│   ├── matcher/       # Fuzzy matching híbrido
│   ├── quotation/     # Lógica de cotización y export
│   └── ui/            # Terminal bonita
└── bd-products/       # Catálogo Excel
```

## Algoritmo de Matching

Usa un enfoque híbrido:
1. **Fuzzy search** - Similitud de strings (sahilm/fuzzy)
2. **Token overlap** - Palabras en común
3. **Key token bonus** - Bonificación por palabras clave importantes
4. **Substring match** - Bonus si uno contiene al otro

**Umbrales:**
- ≥80%: Match automático
- 50-79%: Requiere confirmación (modo interactivo)
- <50%: Sin match, muestra sugerencias

## Dependencias

- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Excelize](https://github.com/xuri/excelize) - Excel read/write
- [fuzzy](https://github.com/sahilm/fuzzy) - Fuzzy matching
- [color](https://github.com/fatih/color) - Terminal colors
- [tablewriter](https://github.com/olekukonko/tablewriter) - ASCII tables
- [spinner](https://github.com/briandowns/spinner) - Progress spinners
- [promptui](https://github.com/manifoldco/promptui) - Interactive prompts

## Licencia

MIT
