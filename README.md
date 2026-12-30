# Who's Calling? Build a private service with Go and Tailscale

Time: 30 to 45 minutes.

## Goal

Build a web service that only devices on your tailnet can reach. It tells each caller who they are and lets only one user into `/admin`.

You need Go 1.27.4 or newer, a Tailscale account, and a second device on the same tailnet (a phone works). The starter program embeds Tailscale itself, so the computer running it does not need the Tailscale client.

## Step 1: Add a Go program to your tailnet (10 minutes)

Open a terminal in this folder and run:

```sh
cd starter
go run .
```

The first build downloads Tailscale's dependencies. Open the login URL printed in the terminal, sign in, and approve the new device. Find `lab-portal` in the Machines page of the Tailscale admin console.

On your phone, connect to Tailscale and open `http://lab-portal`. If MagicDNS is off, use the Tailscale IP address shown for `lab-portal`.

Expected result:

```text
Hello from your tailnet
```

`tsnet.Server` creates the node. `srv.Listen("tcp", ":80")` listens on that node's tailnet address. `http.Serve` then works as it does with any other HTTP listener.

## Step 2: Identify the caller (10 minutes)

Stop the program with Ctrl+C. In `starter/main.go`, add this import:

```go
"html"
```

After the listener starts, get a local client:

```go
lc, err := srv.LocalClient()
if err != nil {
    log.Fatal(err)
}
```

Replace the greeting handler with:

```go
mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
    who, err := lc.WhoIs(r.Context(), r.RemoteAddr)
    if err != nil {
        http.Error(w, "could not identify caller", http.StatusInternalServerError)
        return
    }
    fmt.Fprintf(w, "You are %s on %s\n", html.EscapeString(who.UserProfile.LoginName), html.EscapeString(who.Node.ComputedName))
})
```

Run `go run .` again. On your phone, the page should show your Tailscale login and your phone's device name, for example `You are YOUR_LOGIN on phone`.

The identity comes from the connection itself. A caller cannot change it by sending a header claiming to be someone else.

## Step 3: Restrict a page to one user (10 minutes)

Stop the program. Add these imports:

```go
"flag"
"strings"
```

At the beginning of `main`, read the allowed login from a command-line flag. Remove the old TODO comment when you add the new handler.

```go
allow := flag.String("allow", "", "Tailscale login allowed to open /admin")
flag.Parse()
if strings.TrimSpace(*allow) == "" {
    log.Fatal("set -allow to your Tailscale login")
}
```

Before `http.Serve`, add:

```go
mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
    who, err := lc.WhoIs(r.Context(), r.RemoteAddr)
    if err != nil || who.Node.IsTagged() || !strings.EqualFold(who.UserProfile.LoginName, *allow) {
        http.Error(w, "not allowed", http.StatusForbidden)
        return
    }
    fmt.Fprintln(w, "admin area")
})
```

Start it with your own login:

```sh
go run . -allow YOUR_LOGIN
```

Open `http://lab-portal/admin`. You should see `admin area`. Stop the program and restart it with a different login, such as `go run . -allow other@example.com`. The same page should now say `not allowed`.

Tagged devices belong to a service role rather than a person, so this lab denies them access to `/admin`.

## Step 4: Check where the service is reachable (10 minutes)

Before starting the program, record the host's TCP listeners:

- Linux: `ss -tln`
- macOS: `lsof -nP -iTCP -sTCP:LISTEN`
- Windows PowerShell: `Get-NetTCPConnection -State Listen | Sort-Object LocalPort | Format-Table LocalAddress,LocalPort,OwningProcess`

Start the program and run the same command in a second terminal. There should be no new TCP listener on port 80. Tailscale can still use UDP sockets to carry encrypted traffic.

If you have a device that is not on your tailnet, try opening the same address from it. The page should not load.

Restart with your own login before the final check. When you finish, stop the program and remove the `lab-portal` device from the admin console.

## Final check

- [ ] The home page shows the caller's Tailscale login and device.
- [ ] `/admin` returns 200 to the allowed user.
- [ ] `/admin` returns 403 to a different user and to tagged devices.
- [ ] The host has no new TCP listener on port 80, and the router needs no port forwarding.
- [ ] The learner explains how the app identifies callers and why the service is private.

## Offline tests and solution

The completed version is in `solution/`. Run its offline tests from this folder:

```sh
cd solution
go test ./...
```

These tests use simulated callers. They do not connect to a tailnet. To run the completed service live:

```sh
go run . -allow YOUR_LOGIN
```

## Troubleshooting

- **The build says a newer Go version is required.** Run `go version` and install Go 1.27.4 or newer.
- **The phone cannot open `lab-portal`.** Make sure the phone is connected to the same tailnet and your access policy allows it to reach the node on TCP port 80. Try the node's Tailscale IP address.
- **The device has a name like `lab-portal-1`.** An earlier device is still registered. Open the address of the new device, or remove the old one.
- **`/admin` always returns 403.** Check that `-allow` matches the login shown on the home page, and that the calling device is not tagged.
- **`/admin` lets the wrong person in.** Stop using the service and check that the handler returns immediately after sending 403.

## Stretch

Allow a second user, or log each denied request without recording sensitive information.

## Discussion

Tailscale Funnel can expose a service to the public internet. This lab does not enable Funnel. The service relies on the tailnet for private connectivity, and the application adds its own check for `/admin`.
