---
title: Renderers
description: WebGPU is the renderer on every platform. The OpenGL renderer, chosen with the gl build tag, is deprecated.
weight: 3
---

Bellui draws with **WebGPU**. On each platform that means the native graphics
API: Metal on Apple platforms, Vulkan on Linux and Android, Direct3D 12 on
Windows, and the browser's own WebGPU on the web. One set of shaders drives
all of them. Build without any renderer tag to use it.

The older **OpenGL** renderer (OpenGL, OpenGL ES and WebGL) is **[deprecated](https://github.com/belluikit/bellui/blob/{{% version %}}/docs/webgpu.md#the-gl-backend-is-deprecated)**.
It is still maintained and tested, and there is no plan to remove it, but it
is meant only for targets where WebGPU cannot run. Choose it at build time
with the `gl` tag:

| Build | Renderer | Command |
| --- | --- | --- |
| default | WebGPU | `go build .` |
| deprecated | OpenGL / GLES / WebGL | `go build -tags gl .` |

There is no runtime switch; the tag decides what is compiled in.

## Where WebGPU runs

| Platform | Graphics API | Status |
| --- | --- | --- |
| macOS | Metal | Verified |
| Linux (Wayland and X11) | Vulkan | Verified on Wayland; X11 builds and renders off-screen |
| Windows | Direct3D 12 | Verified |
| Web (WebAssembly) | Browser WebGPU | Verified in Chromium |
| Android | Vulkan | Verified on a device |
| iOS Simulator | Metal | Verified |
| iOS device | Metal | Verified on iPad |

The deprecated OpenGL renderer supports the same desktop, mobile and web
platforms. The BSDs have no WebGPU renderer, so a BSD build uses the OpenGL
renderer without the tag.

## What WebGPU needs

**On the desktop**, the build links the native wgpu-native library through cgo.
The library comes as per-platform Go modules (`github.com/belluikit/webgpu/libs-*`),
so there is
nothing to install beyond the [prerequisites](../prerequisites/). Two things
to know:

- Stray C linker or compiler flags in your environment can break the link. If
  the link step fails, try again with them cleared:

  ```sh
  CGO_LDFLAGS='' CGO_CFLAGS='' go build .
  ```

- Running the app needs a working GPU driver: Metal, Vulkan (a real GPU or the
  `lavapipe` software driver) or Direct3D 12. Building does not.

**On the web**, the browser provides WebGPU, so there is no native library and
no cgo. The page must be served from a secure context (HTTPS or `localhost`),
and the browser must support WebGPU. See [Web](/docs/platforms/web/).

**On Android and iOS**, the `bellui` command packages the right native library
for the target. See [Mobile](/docs/platforms/mobile/).

## Partial repaint

On desktop, and on Android and iOS with the default WebGPU renderer, Bellui
redraws only the part of the window that changed in each frame and keeps
the rest. Web builds, and Android and iOS builds with `-tags gl`, redraw the
whole window every frame. To turn partial repaint off, set
`BELLUI_PARTIAL_REPAINT=0` when you run the app, or build with the
`nopartialrepaint` tag:

```sh
BELLUI_PARTIAL_REPAINT=0 go run .
go build -tags nopartialrepaint .
```

The variable is read once, at startup.

## When to use the OpenGL renderer

Use `-tags gl` only when the target has no usable WebGPU: an older GPU or
driver without Vulkan or Direct3D 12 support, a virtual machine without one,
a browser without WebGPU, or a build environment where linking wgpu-native is
not possible. The OpenGL build links no wgpu-native at all.

Two canvas types work only under the OpenGL renderer, and are deprecated with
it: [`canvas.GLView`](https://pkg.go.dev/github.com/belluikit/bellui/canvas#GLView)
and [`canvas.GLContext`](https://pkg.go.dev/github.com/belluikit/bellui/canvas#GLContext).
Under WebGPU a `GLView` draws nothing and logs why. For GPU-drawn content
that works with every renderer, use
[`canvas.Scene3D`](https://pkg.go.dev/github.com/belluikit/bellui/canvas#Scene3D),
or a [`canvas.Raster`](/docs/concepts/canvas-objects/#the-canvas-primitives)
that you push pixels to.
