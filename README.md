# Bare Bones Shader DRM

A very simple DRM for Unity shaders. It is a Go server and a C# editor script.

<img width="831" height="507" alt="The Shader DRM window next to a material showing the demo shader" src="https://github.com/user-attachments/assets/3c8737c0-e50d-4ca9-b9da-8bb19a0a03fe" />

The shader is not in the package you give people. It stays on the server. Go makes the decisions, and C# only does what the server allowed, using the source the server sent.

This is close to how my own shader DRM started out. It is an old approach and it is not what I use now. I am posting it because it shows the basic logic clearly, including the places where it is weak.

Treat this repo as a demo, a proof of concept. It is not a finished DRM.

## How it works

1. You press Apply in Unity. The script sends your access key, a machine ID and the name of the shader to the server.
2. The server looks the key up in its allow list.
3. If the key is allowed, the server sends back the shader source. If it is not, the server sends back a reason and no source.
4. The script builds the shader in memory from that source and puts it on your material. It never saves the source to a file.

The C# side has no check of its own. There is no "is this user allowed" code in it to remove, because the server decides before anything is sent.

## What is in the repo

```
main.go                            the server
main_test.go                       tests for the server
allowlist.json                     the allow list, with one demo key in it
shaders/Demo.shader                sample shader the server hands out
unity/Editor/ShaderDRMClient.cs    talks to the server and builds the shader
unity/Editor/ShaderDRMWindow.cs    the window under Tools > Shader DRM
```

The server uses only the Go standard library.

## Setup

You need Go 1.22 or newer and Unity 2022.3. The sample shader is written for the built-in render pipeline.

### Server

```
go run .
```

It listens on port 8080. Use `-addr`, `-allow` and `-shaders` to change the port and the file locations.

The allow list in `allowlist.json` already has one access key in it, `Thisisakey`, so the demo works as soon as you start it. That key is public, since it is in this repo. Change it before you run the server anywhere other people can reach.

`go test ./...` runs the tests.

### Unity

1. Copy `unity/Editor` into your project's `Assets` folder.
2. Open Tools > Shader DRM.
3. Check the server address and the access key. They start as `http://localhost:8080` and `Thisisakey`, which is right if the server is on the same machine and you have not changed the key.
4. Pick a material and press Apply.

The
