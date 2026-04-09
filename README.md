# Lem-in 

## Proposed Structure 
```
lem-in/
├── cmd/
│   └── lem-in/
│       └── main.go          // entrypoint: args -> app.Run -> print error/result
├── internal/
│   ├── app/
│   │   └── run.go           // orchestration: parse -> validate -> solve -> simulate
│   │
│   ├── domain/
│   │   ├── farm.go          // Room, Farm
│   │   ├── path.go          // Path, Plan
│   │   └── move.go          // Move
│   │
│   ├── parser/
│   │   ├── parser.go        // Parse(lines) -> Farm
│   │   └── validate.go      // semantic/input validation
│   │
│   ├── graph/
│   │   ├── bfs.go           // shortestDistance, distancesToEnd
│   │   └── paths.go         // candidate path search
│   │
│   ├── solver/
│   │   ├── selector.go      // choose compatible path set
│   │   └── distribute.go    // ants distribution across paths
│   │
│   ├── simulator/
│   │   └── simulate.go      // turn-by-turn movement generation
│   │
│   └── input/
│       └── printer.go       // raw input + moves formatting/output
│
├── pkg/
│   └── errs/
│       └── invalid.go       // ERROR: invalid data format...
│
└── README.md
```