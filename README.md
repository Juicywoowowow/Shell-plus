# Shell++ (spp)

A transpiler that compiles Shell++ (`.spp`) files to Bash shell scripts (`.sh`). Shell++ adds modern programming features to shell scripting including **type checking**, **try/catch error handling**, and **improved loop constructs**.

## Features

- **Static Type Checking**: Catch type errors at compile time
- **Type Annotations**: `string`, `int`, `bool`, `array<T>`
- **Try/Catch/Finally**: Proper error handling
- **Modern Loops**: C-style `for`, `foreach`, and `while` loops
- **Functions**: Typed parameters and return values
- **Go-style Syntax**: Clean and familiar syntax

## Installation

```bash
# Clone the repository
git clone https://github.com/Juicywoowowow/Shell-plus.git
cd Shell-plus

# Build
make build

# The binary will be at build/spp
```

## Usage

```bash
# Transpile a file (outputs hello.sh)
./build/spp hello.spp

# Specify output file
./build/spp -o output.sh hello.spp

# Type-check only (no output)
./build/spp --check hello.spp

# Verbose mode
./build/spp -v hello.spp
```

## Language Syntax

### Variables

```spp
let name: string = "hello"
let count: int = 42
let enabled: bool = true
let items: array<string> = ["a", "b", "c"]
```

### Functions

```spp
func greet(name: string): string {
    echo "Hello, $name"
    return $name
}

greet("World")
```

### Control Flow

```spp
if ($count > 10) {
    echo "Large"
} elif ($count > 5) {
    echo "Medium"
} else {
    echo "Small"
}
```

### Loops

```spp
// C-style for loop
for (i := 0; i < 10; i++) {
    echo $i
}

// Foreach loop
foreach item in $items {
    echo $item
}

// While loop
while ($count > 0) {
    echo $count
    count -= 1
}
```

### Error Handling

```spp
try {
    risky_command()
} catch (err) {
    echo "Error: $err"
} finally {
    cleanup()
}
```

## Examples

See the `examples/` directory for complete examples:

- `hello.spp` - Basic hello world with typed variables
- `tryCatch.spp` - Error handling demonstration
- `loops.spp` - Loop constructs demonstration

## Building from Source

```bash
# Build the compiler
make build

# Clean build artifacts
make clean
```

## License

MIT License
