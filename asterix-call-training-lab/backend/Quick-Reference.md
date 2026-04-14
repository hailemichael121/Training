Quick Reference Card
Command	What It Does
docker-compose up -d	Start Asterisk in background
docker-compose down	Stop Asterisk
docker exec -it asterisk-lab asterisk -rvvv	Enter Asterisk CLI
go run main.go	Run the Go backend
sipp -sn uac 127.0.0.1:5060 -m 1 -s 300 -aa	Make a test call
curl http://localhost:8081/calls	See active callsQuick Reference Card
Command	What It Does
docker-compose up -d	Start Asterisk in background
docker-compose down	Stop Asterisk
docker exec -it asterisk-lab asterisk -rvvv	Enter Asterisk CLI
go run main.go	Run the Go backend
sipp -sn uac 127.0.0.1:5060 -m 1 -s 300 -aa	Make a test call
curl http://localhost:8081/calls	See active calls


# 📚 TELECOM & GO COMPLETE GLOSSARY & CHEATSHEET

## 🔤 ACRONYMS - What They Mean & How We Use Them

### Telephony Acronyms

| Acronym | Full Name | What It Means | How We Use It |
|---------|-----------|---------------|---------------|
| **SIP** | Session Initiation Protocol | The "language" phones use to start calls | Our softphones use SIP to call Asterisk on port 5060 |
| **RTP** | Real-time Transport Protocol | Carries the actual voice audio | Once SIP sets up a call, RTP sends the voice packets |
| **PJSIP** | PJProject SIP | Asterisk's modern SIP module | We configured `pjsip.conf` for extensions 100, 200, guest |
| **ARI** | Asterisk REST Interface | API to control Asterisk from code | Our Go backend uses ARI to answer/play/hangup calls |
| **AMI** | Asterisk Manager Interface | Older TCP API for Asterisk | We don't use it - ARI is better |
| **IVR** | Interactive Voice Response | "Press 1 for sales, 2 for support" | Our `executeIVR()` function creates this |
| **DTMF** | Dual-Tone Multi-Frequency | Touch-tone key presses | When caller presses "1", we detect it via `ChannelDtmfReceived` |
| **PBX** | Private Branch Exchange | A phone system for an office | Asterisk is a PBX |
| **PSTN** | Public Switched Telephone Network | Traditional phone network | Real phone numbers connect through this |
| **WebRTC** | Web Real-Time Communication | Browser-based calling | Not used yet - future feature |
| **SDP** | Session Description Protocol | Describes media capabilities | Sent during SIP call setup |
| **NAT** | Network Address Translation | Helps calls work through routers | Configured in `pjsip.conf` |

### Docker & Infrastructure Acronyms

| Acronym | Full Name | What It Means | How We Use It |
|---------|-----------|---------------|---------------|
| **Docker** | (Not an acronym) | Container platform | Runs Asterisk without installing it |
| **YAML** | YAML Ain't Markup Language | Configuration file format | `docker-compose.yml` syntax |
| **UDP** | User Datagram Protocol | Fast, connectionless network protocol | SIP uses UDP port 5060 |
| **TCP** | Transmission Control Protocol | Reliable, connection-based protocol | HTTP/WebSocket use TCP |
| **HTTP** | Hypertext Transfer Protocol | Web communication | ARI REST API uses HTTP |
| **WS/WSS** | WebSocket / WebSocket Secure | Real-time bidirectional communication | ARI events stream via WebSocket |
| **JSON** | JavaScript Object Notation | Data format | API requests/responses are JSON |
| **CORS** | Cross-Origin Resource Sharing | Allows frontend to call backend | Our middleware adds CORS headers |

### Go Language Acronyms

| Acronym | Full Name | What It Means | Example |
|---------|-----------|---------------|---------|
| **GOPATH** | Go Path | Where Go code lives (old way) | Not used with modules |
| **GOROOT** | Go Root | Where Go is installed | `/usr/local/go` |
| **GC** | Garbage Collector | Automatic memory cleanup | Go does this for us |
| **SIGINT** | Signal Interrupt | Ctrl+C signal | Handles graceful shutdown |

## 📁 FILE NAME MEANINGS

| File | What It Does | Why This Name |
|------|-------------|---------------|
| `pjsip.conf` | PJSIP configuration | **PJ** = PJProject, **SIP** = Session Initiation Protocol |
| `extensions.conf` | Dial plan rules | Defines what happens when someone dials an **extension** |
| `ari.conf` | ARI user settings | **A**sterisk **R**EST **I**nterface |
| `http.conf` | HTTP server settings | Enables ARI's web server |
| `sipp` | SIP testing tool | **SIP** **P**acket **P**roducer |
| `go.mod` | Go module definition | Defines our module name and dependencies |
| `go.sum` | Dependency checksums | Ensures dependencies haven't been tampered with |

## 🐹 GO LANGUAGE CHEATSHEET

### Visibility Rules (Public vs Private)

```go
// CAPITAL FIRST LETTER = PUBLIC (exported, visible outside package)
type PublicStruct struct {
    PublicField  string  // Can be accessed from other packages
}

func PublicFunction() {}  // Can be called from other packages

// lowercase first letter = PRIVATE (unexported, only visible in this package)
type privateStruct struct {
    privateField  string  // Only visible in this package
}

func privateFunction() {}  // Only callable within this package
```

### Type Declarations - Visual Guide

```go
// STRUCT - A "blueprint" for data
// Think of it like: A "Car" blueprint with properties
type Car struct {
    Make   string    // String property
    Year   int       // Integer property
    Engine Engine    // Nested struct
}

// INTERFACE - A "contract" of behavior
// Think of it like: "Anything that can Drive() is a Drivable"
type Drivable interface {
    Drive() string           // Must return a string
    Honk(times int)          // Must accept an int parameter
}

// FUNCTION - A reusable block of code
// func Name(param Type) ReturnType { body }
func Add(x int, y int) int {
    return x + y
}

// METHOD - A function attached to a struct
// func (receiver Type) Name(params) ReturnType { body }
func (c Car) Drive() string {
    return "Vroom! " + c.Make
}
```

### Parameters & Return Values - Visual Guide

```go
// PARAMETER: Input to a function
// Format: name Type
func Greet(name string, age int) {
    fmt.Printf("Hello %s, you are %d", name, age)
}

// RETURN VALUE: Output from a function
func Add(x int, y int) int {        // Returns an int
    return x + y
}

func Divide(x, y float64) (float64, error) {  // Returns TWO values
    if y == 0 {
        return 0, errors.New("cannot divide by zero")
    }
    return x / y, nil
}

// NAMED RETURN VALUES (not recommended for beginners)
func Split(sum int) (x, y int) {
    x = sum * 4 / 9
    y = sum - x
    return  // "naked" return - returns x and y
}
```

### Goroutines - Visual Explanation

```go
// GOROUTINE = A lightweight thread
// Think of it like: Multiple workers doing tasks simultaneously

// WITHOUT goroutine (sequential - one after another)
func makeCoffee() {
    boilWater()      // Wait 2 seconds
    grindBeans()     // Wait 1 second
    brew()           // Wait 3 seconds
    // Total: 6 seconds
}

// WITH goroutines (concurrent - all at once)
func makeCoffeeConcurrent() {
    go boilWater()      // Start boiling (runs in background)
    go grindBeans()     // Start grinding (runs in background)
    time.Sleep(4 * time.Second)  // Wait for everything
    brew()              // Then brew
    // Total: ~4 seconds
}

// Common patterns:
go func() {
    // This runs in the background
    for {
        fmt.Println("Tick")
        time.Sleep(1 * time.Second)
    }
}()

// CHANNEL - How goroutines communicate
// Think of it like: A pipe that goroutines can send messages through
messages := make(chan string)

go func() {
    messages <- "Hello from goroutine!"  // Send into channel
}()

msg := <-messages  // Receive from channel (blocks until received)
fmt.Println(msg)
```

### Error Handling Patterns

```go
// PATTERN 1: Return error as second value
result, err := doSomething()
if err != nil {
    log.Fatal("Failed:", err)
}

// PATTERN 2: Handle specific error types
if errors.Is(err, sql.ErrNoRows) {
    // No results found - handle specially
}

// PATTERN 3: Custom errors
var ErrGatherTimedOut = errors.New("gather timed out")

func gather() error {
    // ... something fails ...
    return ErrGatherTimedOut
}
```

### Mutex (Lock) - Visual Explanation

```go
// MUTEX = "Mutual Exclusion" - Prevents multiple goroutines from
// accessing shared data at the same time

// WITHOUT mutex (RACE CONDITION - BAD!)
var counter int

func increment() {
    counter++  // Multiple goroutines might do this at same time = BAD!
}

// WITH mutex (THREAD SAFE - GOOD!)
var (
    counter int
    mu      sync.Mutex  // The "lock"
)

func increment() {
    mu.Lock()           // 🔒 "I'm using this, wait your turn!"
    counter++           // Safe to modify
    mu.Unlock()         // 🔓 "I'm done, next person can go"
}

// RWMutex = Read-Write Mutex
// Allows multiple READERS at same time, but only ONE WRITER
var (
    data map[string]string
    rwMu sync.RWMutex
)

func read(key string) string {
    rwMu.RLock()         // 🔓 Multiple readers allowed
    defer rwMu.RUnlock()
    return data[key]
}

func write(key, value string) {
    rwMu.Lock()          // 🔒 Only one writer, no readers allowed
    defer rwMu.Unlock()
    data[key] = value
}
```

### Interface Implementation - Visual

```go
// Interface defines WHAT something can do
type Speaker interface {
    Speak() string
}

// Structs define HOW they do it
type Dog struct {
    Name string
}

// Dog implements Speaker by having a Speak() method
func (d Dog) Speak() string {
    return "Woof! I'm " + d.Name
}

type Cat struct {
    Name string
}

// Cat also implements Speaker
func (c Cat) Speak() string {
    return "Meow! I'm " + c.Name
}

// Now we can use them interchangeably!
func MakeItSpeak(s Speaker) {
    fmt.Println(s.Speak())
}

// Usage:
dog := Dog{Name: "Rex"}
cat := Cat{Name: "Whiskers"}
MakeItSpeak(dog)  // "Woof! I'm Rex"
MakeItSpeak(cat)  // "Meow! I'm Whiskers"
```

### Common Go Patterns in Our Project

```go
// PATTERN: Constructor Function (starts with "New")
func NewAsteriskClient(cfg config.Config, handler CallHandler) *AsteriskClient {
    return &AsteriskClient{
        config:    cfg,
        http:      &http.Client{Timeout: 10 * time.Second},
        callbacks: handler,
    }
}

// PATTERN: Method with pointer receiver (can modify struct)
func (c *AsteriskClient) Answer(channelID string) error {
    // c is the AsteriskClient instance
    return c.doRequest("POST", "/channels/"+channelID+"/answer", nil)
}

// PATTERN: Defer (runs after function exits)
func readFile() {
    file, err := os.Open("data.txt")
    if err != nil {
        return
    }
    defer file.Close()  // Always runs, even if error occurs later
    // ... read file ...
}

// PATTERN: Select statement (wait for multiple channels)
select {
case digit := <-call.DTMFChan:
    // Got a digit!
    fmt.Println("Digit:", digit)
case <-time.After(5 * time.Second):
    // Timed out waiting
    fmt.Println("Timeout!")
case <-ctx.Done():
    // Cancelled
    return
}
```

### Memory Reference - Quick Visual

```go
// POINTERS: * and &
// & = "address of" (where is it?)
// * = "value at" (what's there?)

x := 42           // x is an int with value 42
p := &x           // p is a *int (pointer to x's location)
fmt.Println(*p)   // Prints 42 (dereference - get the value)
*p = 21           // Change the value at that location
fmt.Println(x)    // Prints 21 (x changed!)

// PASS BY VALUE (copy) vs PASS BY REFERENCE (pointer)
func byValue(val int) {
    val = 100  // Changes COPY, original unchanged
}

func byReference(ptr *int) {
    *ptr = 100  // Changes ORIGINAL through pointer
}

// In our code:
// Value receiver: cannot modify original
func (c Car) Drive() string { return "vroom" }

// Pointer receiver: CAN modify original
func (c *Car) SetYear(y int) { c.Year = y }
```

## 📡 ASTERISK CONCEPTS - Visual Guide

```
┌─────────────────────────────────────────────────────────────────┐
│                         HOW A CALL FLOWS                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  SIPp/Phone ──SIP──► Asterisk ──StasisStart──► Go Backend       │
│                      (PBX)      (WebSocket)     (Our Code)       │
│                                                                  │
│  1. Caller dials                                                │
│  2. Asterisk receives INVITE                                    │
│  3. Asterisk checks dialplan ("stasis-context")                 │
│  4. Asterisk sends "StasisStart" event to Go                    │
│  5. Go answers, plays audio, waits for DTMF                     │
│  6. Go tells Asterisk to hangup                                 │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

## 🎯 QUICK REFERENCE - Everything at a Glance

| Want To... | Command/Code |
|------------|--------------|
| Start Asterisk | `cd asterisk-IVR && docker-compose up -d` |
| Stop Asterisk | `docker-compose down` |
| Enter Asterisk CLI | `docker exec -it asterisk-lab asterisk -rvvv` |
| See active calls | `curl http://localhost:8081/calls` |
| Make test call | `sipp -sn uac 127.0.0.1:5060 -m 1 -s 300 -aa` |
| Build Go app | `go build -o asterix-engine .` |
| Run Go app | `PORT=8081 ./asterix-engine` |
| Format Go code | `go fmt ./...` |
| Download deps | `go mod tidy` |
| Public function | `func DoSomething()` |
| Private function | `func doSomething()` |
| Start goroutine | `go funcName()` |
| Lock for writing | `mu.Lock()` |
| Lock for reading | `mu.RLock()` |
| Defer cleanup | `defer file.Close()` |
| Handle error | `if err != nil { return err }` |

Does this comprehensive glossary and cheatsheet help? Ready to dive back into the code?# 📚 TELECOM & GO COMPLETE GLOSSARY & CHEATSHEET

## 🔤 ACRONYMS - What They Mean & How We Use Them

### Telephony Acronyms

| Acronym | Full Name | What It Means | How We Use It |
|---------|-----------|---------------|---------------|
| **SIP** | Session Initiation Protocol | The "language" phones use to start calls | Our softphones use SIP to call Asterisk on port 5060 |
| **RTP** | Real-time Transport Protocol | Carries the actual voice audio | Once SIP sets up a call, RTP sends the voice packets |
| **PJSIP** | PJProject SIP | Asterisk's modern SIP module | We configured `pjsip.conf` for extensions 100, 200, guest |
| **ARI** | Asterisk REST Interface | API to control Asterisk from code | Our Go backend uses ARI to answer/play/hangup calls |
| **AMI** | Asterisk Manager Interface | Older TCP API for Asterisk | We don't use it - ARI is better |
| **IVR** | Interactive Voice Response | "Press 1 for sales, 2 for support" | Our `executeIVR()` function creates this |
| **DTMF** | Dual-Tone Multi-Frequency | Touch-tone key presses | When caller presses "1", we detect it via `ChannelDtmfReceived` |
| **PBX** | Private Branch Exchange | A phone system for an office | Asterisk is a PBX |
| **PSTN** | Public Switched Telephone Network | Traditional phone network | Real phone numbers connect through this |
| **WebRTC** | Web Real-Time Communication | Browser-based calling | Not used yet - future feature |
| **SDP** | Session Description Protocol | Describes media capabilities | Sent during SIP call setup |
| **NAT** | Network Address Translation | Helps calls work through routers | Configured in `pjsip.conf` |

### Docker & Infrastructure Acronyms

| Acronym | Full Name | What It Means | How We Use It |
|---------|-----------|---------------|---------------|
| **Docker** | (Not an acronym) | Container platform | Runs Asterisk without installing it |
| **YAML** | YAML Ain't Markup Language | Configuration file format | `docker-compose.yml` syntax |
| **UDP** | User Datagram Protocol | Fast, connectionless network protocol | SIP uses UDP port 5060 |
| **TCP** | Transmission Control Protocol | Reliable, connection-based protocol | HTTP/WebSocket use TCP |
| **HTTP** | Hypertext Transfer Protocol | Web communication | ARI REST API uses HTTP |
| **WS/WSS** | WebSocket / WebSocket Secure | Real-time bidirectional communication | ARI events stream via WebSocket |
| **JSON** | JavaScript Object Notation | Data format | API requests/responses are JSON |
| **CORS** | Cross-Origin Resource Sharing | Allows frontend to call backend | Our middleware adds CORS headers |

### Go Language Acronyms

| Acronym | Full Name | What It Means | Example |
|---------|-----------|---------------|---------|
| **GOPATH** | Go Path | Where Go code lives (old way) | Not used with modules |
| **GOROOT** | Go Root | Where Go is installed | `/usr/local/go` |
| **GC** | Garbage Collector | Automatic memory cleanup | Go does this for us |
| **SIGINT** | Signal Interrupt | Ctrl+C signal | Handles graceful shutdown |

## 📁 FILE NAME MEANINGS

| File | What It Does | Why This Name |
|------|-------------|---------------|
| `pjsip.conf` | PJSIP configuration | **PJ** = PJProject, **SIP** = Session Initiation Protocol |
| `extensions.conf` | Dial plan rules | Defines what happens when someone dials an **extension** |
| `ari.conf` | ARI user settings | **A**sterisk **R**EST **I**nterface |
| `http.conf` | HTTP server settings | Enables ARI's web server |
| `sipp` | SIP testing tool | **SIP** **P**acket **P**roducer |
| `go.mod` | Go module definition | Defines our module name and dependencies |
| `go.sum` | Dependency checksums | Ensures dependencies haven't been tampered with |

## 🐹 GO LANGUAGE CHEATSHEET

### Visibility Rules (Public vs Private)

```go
// CAPITAL FIRST LETTER = PUBLIC (exported, visible outside package)
type PublicStruct struct {
    PublicField  string  // Can be accessed from other packages
}

func PublicFunction() {}  // Can be called from other packages

// lowercase first letter = PRIVATE (unexported, only visible in this package)
type privateStruct struct {
    privateField  string  // Only visible in this package
}

func privateFunction() {}  // Only callable within this package
```

### Type Declarations - Visual Guide

```go
// STRUCT - A "blueprint" for data
// Think of it like: A "Car" blueprint with properties
type Car struct {
    Make   string    // String property
    Year   int       // Integer property
    Engine Engine    // Nested struct
}

// INTERFACE - A "contract" of behavior
// Think of it like: "Anything that can Drive() is a Drivable"
type Drivable interface {
    Drive() string           // Must return a string
    Honk(times int)          // Must accept an int parameter
}

// FUNCTION - A reusable block of code
// func Name(param Type) ReturnType { body }
func Add(x int, y int) int {
    return x + y
}

// METHOD - A function attached to a struct
// func (receiver Type) Name(params) ReturnType { body }
func (c Car) Drive() string {
    return "Vroom! " + c.Make
}
```

### Parameters & Return Values - Visual Guide

```go
// PARAMETER: Input to a function
// Format: name Type
func Greet(name string, age int) {
    fmt.Printf("Hello %s, you are %d", name, age)
}

// RETURN VALUE: Output from a function
func Add(x int, y int) int {        // Returns an int
    return x + y
}

func Divide(x, y float64) (float64, error) {  // Returns TWO values
    if y == 0 {
        return 0, errors.New("cannot divide by zero")
    }
    return x / y, nil
}

// NAMED RETURN VALUES (not recommended for beginners)
func Split(sum int) (x, y int) {
    x = sum * 4 / 9
    y = sum - x
    return  // "naked" return - returns x and y
}
```

### Goroutines - Visual Explanation

```go
// GOROUTINE = A lightweight thread
// Think of it like: Multiple workers doing tasks simultaneously

// WITHOUT goroutine (sequential - one after another)
func makeCoffee() {
    boilWater()      // Wait 2 seconds
    grindBeans()     // Wait 1 second
    brew()           // Wait 3 seconds
    // Total: 6 seconds
}

// WITH goroutines (concurrent - all at once)
func makeCoffeeConcurrent() {
    go boilWater()      // Start boiling (runs in background)
    go grindBeans()     // Start grinding (runs in background)
    time.Sleep(4 * time.Second)  // Wait for everything
    brew()              // Then brew
    // Total: ~4 seconds
}

// Common patterns:
go func() {
    // This runs in the background
    for {
        fmt.Println("Tick")
        time.Sleep(1 * time.Second)
    }
}()

// CHANNEL - How goroutines communicate
// Think of it like: A pipe that goroutines can send messages through
messages := make(chan string)

go func() {
    messages <- "Hello from goroutine!"  // Send into channel
}()

msg := <-messages  // Receive from channel (blocks until received)
fmt.Println(msg)
```

### Error Handling Patterns

```go
// PATTERN 1: Return error as second value
result, err := doSomething()
if err != nil {
    log.Fatal("Failed:", err)
}

// PATTERN 2: Handle specific error types
if errors.Is(err, sql.ErrNoRows) {
    // No results found - handle specially
}

// PATTERN 3: Custom errors
var ErrGatherTimedOut = errors.New("gather timed out")

func gather() error {
    // ... something fails ...
    return ErrGatherTimedOut
}
```

### Mutex (Lock) - Visual Explanation

```go
// MUTEX = "Mutual Exclusion" - Prevents multiple goroutines from
// accessing shared data at the same time

// WITHOUT mutex (RACE CONDITION - BAD!)
var counter int

func increment() {
    counter++  // Multiple goroutines might do this at same time = BAD!
}

// WITH mutex (THREAD SAFE - GOOD!)
var (
    counter int
    mu      sync.Mutex  // The "lock"
)

func increment() {
    mu.Lock()           // 🔒 "I'm using this, wait your turn!"
    counter++           // Safe to modify
    mu.Unlock()         // 🔓 "I'm done, next person can go"
}

// RWMutex = Read-Write Mutex
// Allows multiple READERS at same time, but only ONE WRITER
var (
    data map[string]string
    rwMu sync.RWMutex
)

func read(key string) string {
    rwMu.RLock()         // 🔓 Multiple readers allowed
    defer rwMu.RUnlock()
    return data[key]
}

func write(key, value string) {
    rwMu.Lock()          // 🔒 Only one writer, no readers allowed
    defer rwMu.Unlock()
    data[key] = value
}
```

### Interface Implementation - Visual

```go
// Interface defines WHAT something can do
type Speaker interface {
    Speak() string
}

// Structs define HOW they do it
type Dog struct {
    Name string
}

// Dog implements Speaker by having a Speak() method
func (d Dog) Speak() string {
    return "Woof! I'm " + d.Name
}

type Cat struct {
    Name string
}

// Cat also implements Speaker
func (c Cat) Speak() string {
    return "Meow! I'm " + c.Name
}

// Now we can use them interchangeably!
func MakeItSpeak(s Speaker) {
    fmt.Println(s.Speak())
}

// Usage:
dog := Dog{Name: "Rex"}
cat := Cat{Name: "Whiskers"}
MakeItSpeak(dog)  // "Woof! I'm Rex"
MakeItSpeak(cat)  // "Meow! I'm Whiskers"
```

### Common Go Patterns in Our Project

```go
// PATTERN: Constructor Function (starts with "New")
func NewAsteriskClient(cfg config.Config, handler CallHandler) *AsteriskClient {
    return &AsteriskClient{
        config:    cfg,
        http:      &http.Client{Timeout: 10 * time.Second},
        callbacks: handler,
    }
}

// PATTERN: Method with pointer receiver (can modify struct)
func (c *AsteriskClient) Answer(channelID string) error {
    // c is the AsteriskClient instance
    return c.doRequest("POST", "/channels/"+channelID+"/answer", nil)
}

// PATTERN: Defer (runs after function exits)
func readFile() {
    file, err := os.Open("data.txt")
    if err != nil {
        return
    }
    defer file.Close()  // Always runs, even if error occurs later
    // ... read file ...
}

// PATTERN: Select statement (wait for multiple channels)
select {
case digit := <-call.DTMFChan:
    // Got a digit!
    fmt.Println("Digit:", digit)
case <-time.After(5 * time.Second):
    // Timed out waiting
    fmt.Println("Timeout!")
case <-ctx.Done():
    // Cancelled
    return
}
```

### Memory Reference - Quick Visual

```go
// POINTERS: * and &
// & = "address of" (where is it?)
// * = "value at" (what's there?)

x := 42           // x is an int with value 42
p := &x           // p is a *int (pointer to x's location)
fmt.Println(*p)   // Prints 42 (dereference - get the value)
*p = 21           // Change the value at that location
fmt.Println(x)    // Prints 21 (x changed!)

// PASS BY VALUE (copy) vs PASS BY REFERENCE (pointer)
func byValue(val int) {
    val = 100  // Changes COPY, original unchanged
}

func byReference(ptr *int) {
    *ptr = 100  // Changes ORIGINAL through pointer
}

// In our code:
// Value receiver: cannot modify original
func (c Car) Drive() string { return "vroom" }

// Pointer receiver: CAN modify original
func (c *Car) SetYear(y int) { c.Year = y }
```

## 📡 ASTERISK CONCEPTS - Visual Guide

```
┌─────────────────────────────────────────────────────────────────┐
│                         HOW A CALL FLOWS                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  SIPp/Phone ──SIP──► Asterisk ──StasisStart──► Go Backend       │
│                      (PBX)      (WebSocket)     (Our Code)       │
│                                                                  │
│  1. Caller dials                                                │
│  2. Asterisk receives INVITE                                    │
│  3. Asterisk checks dialplan ("stasis-context")                 │
│  4. Asterisk sends "StasisStart" event to Go                    │
│  5. Go answers, plays audio, waits for DTMF                     │
│  6. Go tells Asterisk to hangup                                 │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

## 🎯 QUICK REFERENCE - Everything at a Glance

| Want To... | Command/Code |
|------------|--------------|
| Start Asterisk | `cd asterisk-IVR && docker-compose up -d` |
| Stop Asterisk | `docker-compose down` |
| Enter Asterisk CLI | `docker exec -it asterisk-lab asterisk -rvvv` |
| See active calls | `curl http://localhost:8081/calls` |
| Make test call | `sipp -sn uac 127.0.0.1:5060 -m 1 -s 300 -aa` |
| Build Go app | `go build -o asterix-engine .` |
| Run Go app | `PORT=8081 ./asterix-engine` |
| Format Go code | `go fmt ./...` |
| Download deps | `go mod tidy` |
| Public function | `func DoSomething()` |
| Private function | `func doSomething()` |
| Start goroutine | `go funcName()` |
| Lock for writing | `mu.Lock()` |
| Lock for reading | `mu.RLock()` |
| Defer cleanup | `defer file.Close()` |
| Handle error | `if err != nil { return err }` |

Does this comprehensive glossary and cheatsheet help? Ready to dive back into the code?