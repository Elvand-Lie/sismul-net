Go does not have classes like C++, but it has `structs`, methods, and visibility rules.

Let's separate the concepts.

## 1. Is our `func` public or private?

```
http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprint(w, "Hello")
})
```

The inner `func` is an anonymous function (a function without a name).

It is created inside `main()` and passed to `HandleFunc`. It isn't a public or private named function.

You can also write it as a separate named function:

```
func home(w http.ResponseWriter, r *http.Request) {
    fmt.Fprint(w, "Hello")
}

func main() {
    http.HandleFunc("/", home)
}
```

Here, `home` is a package-level function.

## 2. How does Go determine public and private?

Go uses capitalization to control whether names can be accessed from other packages.

```
func Hello() {} // Exported: accessible from other packages
func hello() {} // Unexported: accessible only within this package
```

This also applies to types and struct fields.

| C++       | Go                                                |
| --------- | ------------------------------------------------- |
| `public`  | Name starts with uppercase                        |
| `private` | Name starts with lowercase (package-private)      |
| `class`   | No direct equivalent; commonly `struct` + methods |

An important difference: lowercase names are package-private, not class-private. Other files belonging to the same Go package can access them.

## 3. Does Go have classes?

Not directly. Instead, Go uses `struct` to store data and methods to define behavior.

For example:

```
type Device struct {
    Name string
}

func (d *Device) PrintName() {
    fmt.Println(d.Name)
}
```

Usage:

```
device := Device{Name: "Laptop"}
device.PrintName()
```

This resembles a C++ class with a field and a member function.

The `(d *Device)` part is called the receiver. It associates the method with `Device`.

## 4. What about functions local to another function?

Go also supports local function variables:

```
func main() {
    greet := func() {
        fmt.Println("Hello")
    }

    greet()
}
```

Here, `greet` is only accessible within its declaring scope.

So, for your current code: the function inside `HandleFunc` is anonymous and passed directly as an argument. It doesn't need a name or a public/private modifier because Go's HTTP server only needs to be able to call it.

Yes, you're correct. `address` contains the string `":8080"`.

Let's break down this line:

```
err := http.ListenAndServe(address, nil)
```

### 1. What type is `err`?

The function `http.ListenAndServe()` has this signature:

```
func ListenAndServe(addr string, handler Handler) error
```

It returns a value of type `error`.

Therefore:

```
err := http.ListenAndServe(address, nil)
```

is equivalent to:

```
var err error = http.ListenAndServe(address, nil)
```

Go automatically infers the variable's type from the function's return type.

The `error` type is a built-in Go interface used to represent errors.

### 2. What exactly is `address`?

Earlier, we wrote:

```
port := 8080
address := fmt.Sprintf(":%d", port)
```

This produces:

```
port    // int: 8080
address // string: ":8080"
```

`fmt.Sprintf()` doesn't print anything to the terminal. It creates and returns a formatted string.

The colon is part of the network address syntax:

- `":8080"` means listen on port 8080 on all available local network interfaces.
- `"127.0.0.1:8080"` means listen only on the local machine.

### 3. What happens when `ListenAndServe()` runs?

```
err := http.ListenAndServe(":8080", nil)
```

Go starts an HTTP server listening on port 8080.

An important detail: `ListenAndServe()` blocks while the server is running.

That means the program normally stays on that line, handling incoming requests, rather than immediately continuing.

If the server cannot start (for example, because port 8080 is already occupied), it returns an `error`.

Then:

```
if err != nil {
    fmt.Println(err)
}
```

Checks whether an error was returned.

`nil` means no error value.

So your understanding is correct: `address` is simply the string `":8080"`, while `err` is a variable of type `error` that receives the result of `ListenAndServe()`.

Almost. You're thinking of CRUD operations, which are commonly implemented using HTTP methods in REST APIs.

CRUD stands for:

- C — Create: Create new data.
- R — Read: Retrieve existing data.
- U — Update: Modify existing data.
- D — Delete: Remove existing data.

HTTP provides methods that commonly correspond to these operations.

| HTTP method | CRUD operation | Example                    |
| ----------- | -------------- | -------------------------- |
| `GET`       | Read           | Retrieve a device          |
| `POST`      | Create         | Register a new device      |
| `PUT`       | Update         | Replace an existing device |
| `PATCH`     | Update         | Modify part of a device    |
| `DELETE`    | Delete         | Remove a device            |

These are conventions, not strict one-to-one rules. For example, `POST` can also trigger an action rather than simply create data.

## How this applies to SismulNet

Consider our new code:

```
http.HandleFunc("GET /devices/new", func(w http.ResponseWriter, r *http.Request) {
    // Display the Add Device form
})
```

Notice:

```
"GET /devices/new"
```

This means:

Only handle GET requests for `/devices/new`.

We can then create another handler:

```
http.HandleFunc("POST /devices/new", func(w http.ResponseWriter, r *http.Request) {
    // Receive submitted form data
    // Create a device
})
```

Both use the same URL path, but they handle different HTTP methods.

- `GET /devices/new` → The user asks to see the registration form.
- `POST /devices/new` → The user submits the form to register a device.

And here's the important distinction: HTTP is the communication protocol; an API defines how software interacts through an interface. Our handlers are HTTP endpoints, whether they're serving HTML pages or processing data.

So yes, we're beginning to implement HTTP request handling in SismulNet, using the same fundamentals commonly used to build REST APIs.

Yes. That's exactly how we should build SismulNet: implement one small piece, connect it to its backend behavior immediately, run it, and verify it works before continuing.

For example, we've written:

```
http.HandleFunc("GET /devices/new", func(w http.ResponseWriter, r *http.Request) {
    // Display the form
})
```

This handles displaying the form, but the form contains:

```
<form method="POST" action="/devices/new">
```

That introduces a dependency: we now need a backend handler to receive the submitted form.

So our next step should be to implement that handler immediately, rather than moving on to another HTML feature.

### Next piece of code

Add this below your GET handler, before `http.ListenAndServe()`:

```
http.HandleFunc("POST /devices/new", func(w http.ResponseWriter, r *http.Request) {
    name := r.FormValue("name")
    region := r.FormValue("region")

    fmt.Fprintf(w, "Device: %s, Region: %s", name, region)
})
```

For now, this only reads and displays the submitted data. It doesn't create or save a device yet.

Test it:

1. Run `go run main.go`.
2. Visit `http://localhost:8080/devices/new`.
3. Enter `Laptop` and select Singapore.
4. Click Create Device.

You should see:

```
Device: Laptop, Region: sgp-1
```

That gives us our next working feedback loop:

HTML form → HTTP POST → Go handler → Read data → HTTP response.

Then we'll implement actual device creation and storage.

And we'll continue this way: one piece of code, understand it, connect its dependencies, test it, then proceed.

You have two problems in your code. Both are straightforward to fix.

## 1. Your GET handler is after `ListenAndServe()`

Currently:

```
err := http.ListenAndServe(address, nil)
if err != nil {
    fmt.Println(err)
}

http.HandleFunc("GET /devices/new", ...)
```

Remember that `http.ListenAndServe()` blocks execution while the server is running.

That means your GET handler won't be registered during normal operation.

Fix: Register both GET and POST handlers before calling `ListenAndServe()`.

## 2. Your POST and GET paths don't match

Your POST handler uses:

```
"POST /device/new"
```

But your HTML form submits to:

```
<form method="POST" action="/devices/new">
```

Notice the difference:

- `/device/new` — singular
- `/devices/new` — plural

These are different URL paths.

Fix: Both should use `/devices/new`.

## 3. Corrected `main.go`

```
package main

import (
    "fmt"
    "net/http"
)

type Node struct {
    Name   string
    Region string
    Online bool
}

func main() {
    node := Node{
        Name:   "sgp-1",
        Region: "Singapore",
        Online: true,
    }

    // Dashboard
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "text/html; charset=utf-8")

        fmt.Fprint(w, "<h1>SismulNet</h1>")
        fmt.Fprintf(w, "<p>Region: %s</p>", node.Region)
        fmt.Fprint(w, `<a href="/devices/new">+ Add Device</a>`)
    })

    // GET: Display Add Device form
    http.HandleFunc("GET /devices/new", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "text/html; charset=utf-8")

        fmt.Fprint(w, "<h1>Add Device</h1>")
        fmt.Fprint(w, `
            <form method="POST" action="/devices/new">
                <input type="text" name="name" placeholder="Device name" required>
                <select name="region">
                    <option value="sgp-1">Singapore</option>
                </select>
                <button type="submit">Create Device</button>
            </form>
        `)
    })

    // POST: Receive submitted data
    http.HandleFunc("POST /devices/new", func(w http.ResponseWriter, r *http.Request) {
        name := r.FormValue("name")
        region := r.FormValue("region")

        fmt.Fprintf(w, "Device: %s, Region: %s", name, region)
    })

    // Start server last
    port := 8080
    address := fmt.Sprintf(":%d", port)

    fmt.Printf("Server running at http://localhost:%d\n", port)

    err := http.ListenAndServe(address, nil)
    if err != nil {
        fmt.Println(err)
    }
}
```

## 4. Test it

Restart using `go run main.go`, then navigate to:

`http://localhost:8080/devices/new`

Enter `Laptop` and click Create Device.

The result should be:

```
Device: Laptop, Region: sgp-1
```

This confirms that both handlers are working.

The fundamental rule to remember: Register your HTTP handlers first, then start the HTTP server. And make sure the form's `action` matches the POST handler's URL.

Also, your `/` handler is a catch-all route, but Go's router chooses the more specific `/devices/new` route when it matches, so those handlers can coexist.

Once this works, our next step is to actually store the device, rather than simply printing its name and region.