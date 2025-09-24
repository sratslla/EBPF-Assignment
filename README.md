
# eBPF Golang Assignment

The `go-server` directory contains a server that listens on two ports - 4040 and 5050.
Start the server by running the following command
```bash
$ ./myprocess 
```

### 1. Drop packets on a port
#### Important Need Clang and llvm
```
sudo apt update
sudo apt install llvm
sudo apt install clang
```

Uses XDP.

Arguments:

1. Network interface name (required, for example `eth0`, `lo`, etc.)
2. Port (optional, defaults to 4040 if not specified)

Build by running
```bash
$ go generate
$ go build -o packet-drop .
```
Commands to run the program
```bash
$ sudo ./packet-drop lo

$ sudo ./packet-drop lo 5050
```

Run the server in Server Folder

```
go run main.go
```

Then 
```
curl 127.0.0.1:4040
curl 127.0.0.1:5050
```

### 2. Allow packets only at a specific port for a process
Uses `lsm/socket_accept`.

```
sudo apt-get update
sudo apt-get install libbpf-dev clang llvm -y
```

Check if bpf is in active lsm list - 
```
cat /sys/kernel/security/lsm
```

You should see something like ```lockdown,yama,apparmor,bpf```

If bpf is missing → add it via GRUB:
```
sudo nano /etc/default/grub
Set:
GRUB_CMDLINE_LINUX="lsm=bpf,lockdown,yama,apparmor"
```


Arguments:

1. Process name (required, for example `myprocess`)
2. Port (optional, defaults to 4040 if not specified)

NOTE: Start the eBPF program before starting the server.

Build by running
```bash
$ go generate
$ go build -o drop-process .
```
Commands to run the program
```bash
$ sudo ./drop-process myprocess # allows packets only at port 4040 and drops at all other ports

$ sudo ./drop-process myprocess 5050 # allows packets only at port 5050 and drops at all other ports


$ ./myprocess

curl 127.0.0.1:4040
curl 127.0.0.1:5050
```