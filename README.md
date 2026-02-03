# Tasmota Plug WebUI

## Description

Manage the state of my Tasmota plugs as none of the free apps seem to work.

## Psuedo code

init:
    Read the config file /home/settings/plugs.json to load the plug IP/DNS into an array
    Listen

HTTP request:
    If POST
        Get plug IP and desired state from form
        HTTP POST to that plug

    For each plug
        HTTP call to get the current status of the plug
        Display the each plug and set current state in a form


## Building

`$ podman build -t plugs .`

## Running

Run the container specifying the path to the plugs.json config file, and the CSS

`$ podman run -e DEBUG=false -p 8080:8080 -v .:/home/settings:Z localhost/plugs:latest`

## Configuration

The config JSON contains the web server address (IP or DNS) for the local reload, and then an array of IP addresses of the plugs being managed.

For example:
```
{"webserver":"192.168.6.80","plugs": ["192.168.6.51","192.168.6.52","192.168.6.53","192.168.6.54"]}
```

## Running

It can be run locally:

`go run main.go`

Or as a container:

`podman run ...`

Or installed as a service (as the containerised version runs slowly on the pi):

```
mkdir ~/plugs
cp plugs.json main.go ~/plugs
cp tasmota-plugs-web.service ~/.config/systemd/user
systemctl --user start tasmota-plugs-web.service 
systemctl --user status tasmota-plugs-web.service
```
