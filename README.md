# Bare Bones Shader DRM

A very simple DRM for Unity shaders. It is a Go server and a C# editor script.

<img width="831" height="507" alt="The Shader DRM window next to a material showing the demo shader" src="https://github.com/user-attachments/assets/3c8737c0-e50d-4ca9-b9da-8bb19a0a03fe" />
<img width="486" height="113" alt="DRM2" src="https://github.com/user-attachments/assets/8b5eb459-858f-435f-ac11-fe5b1d057567" />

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

The shader only exists in memory, so after you restart Unity you press Apply again.

### Trying a refusal

Change the key in `allowlist.json` to something else and press Apply. The server reads the file on every request, so you do not need to restart it.

<img width="899" height="503" alt="img3" src="https://github.com/user-attachments/assets/576e2df4-ba10-494a-b310-8e065d261ecc" />

### Tying a key to one machine

An entry in the allow list can name a machine:

```json
{ "key": "some-long-random-key", "machine": "the machine ID the client sends", "note": "optional" }
```

If `machine` is empty, the key works on any machine.

### Running it somewhere else

The server uses plain HTTP so it works on your own machine with no setup. If you run it anywhere else, put HTTPS in front of it.

## What it does well

- The shader source is not in the package, so sharing the package does not share the shader.
- You can take access away. Remove a key and the next request from it is refused.
- Nobody can patch the check out of the client, because the check is not in the client.
- You update the shader in one place and everyone gets the new one on their next request.

## Where it falls short

On its own this only stops casual copying. These are the main problems, with the general idea of what helps for each.

- The C# can be read. C# decompiles back to almost the original code, so anyone can see how the script talks to the server and write their own client. Making the client harder to read and change helps, but it only raises the skill needed.
- The source still reaches the user's machine. The server only controls who it sends the source to. Once it arrives, it is on a computer the user controls. Nothing fully fixes this. What you can do is make getting it out take real work.
- Keys can be shared. The key and the machine ID are just text in a request, so they can be copied or passed to a friend. It helps to limit where and how often a key works, watch for sharing, and remove keys that get shared.
- One copy is enough. Someone who copies the source once does not need the server again. Removing their key stops new requests, not the copy they already have. The best answer I know is to keep updating, so an old copy is worth less over time, and to watermark each copy. With a watermark you can tell whose copy leaked, revoke their access and, if possible, stop any further leaks of the updated work.
- The server does not keep track of anything. There is no logging and no rate limit, so you cannot tell abuse from normal use. Logging requests and limiting how fast one key can ask covers most of that.

## Why there is no C++ here

This is meant to be a bare repo that shows the idea behind asset DRM. C# is the easy way to do that, because it works directly with Unity. C++ gets complex fast for what this repo is trying to show.

For a published product I would recommend putting everything you can into C++ or onto the server. In a perfect world, everything would be very hard to even look through.

## Why the allow list is a JSON file

A real version would keep its keys in a database. This one uses a plain JSON file because it keeps the demo small. You can open it, read it and change a key by hand. There is nothing to install or set up, and the server stays on the Go standard library.

If you build your own DRM from this example, use a real database for your keys, not my JSON file. The file is only here to keep the example easy to follow. With real users, keys get added and removed while the server is running and you want a record of who asked for what. A file you edit by hand does not hold up for that.

## Why you need layers

Good DRM is like an ogre. It has layers.

Every fix above has its own weak spot, so no single one is enough. What works is stacking different kinds of protection, so each one covers what the one under it misses. Getting past one check takes an afternoon. Getting past several different ones takes a lot more skill and time.

The server is the strongest part, because it is the only part the user cannot read or change. Anything that can be decided there should be.

Every layer also costs something. It is one more thing that can break for a paying user, so each one has to be worth it.

This repo is only the bottom layer. What you put on top of it is up to you.

## What no DRM can do

The graphics card has to run the shader, so a compiled version of it is always in the final build, and compiled code can be turned back into something readable. The goal is to make taking the shader cost more time than it is worth. Making it impossible is not on the table.

## Status

This is a demo and a proof of concept. It is here to learn from. Do not use it as it is to protect something you sell.

## License

CC BY-NC 4.0 (Creative Commons Attribution-NonCommercial 4.0 International). You can use, share and change this as long as you give credit and do not use it commercially. The full text is in the LICENSE file.
