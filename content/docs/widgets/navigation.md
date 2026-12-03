---
title: Navigation
description: The MD3 top app bar, navigation bar, navigation rail, navigation drawer and bottom app bar.
weight: 5
---

Navigation widgets move the user between the main screens of your app. They
show destinations and report which one was tapped. Swapping the content is up
to you.

{{< screenshot name="navigation" alt="The gallery's Navigation page: a navigation bar with Home, Search and Profile, and a navigation rail beside a content area" >}}

## Which one to use

| You want | Use |
| --- | --- |
| A title bar with a menu or back icon and actions | `TopAppBar` |
| 3 to 5 main destinations along the bottom, on a phone | `NavigationBar` |
| 3 to 7 destinations down the side, on a tablet or desktop | `NavigationRail` |
| Many destinations in a panel that slides in | `NavigationDrawer` |
| A bottom bar with actions and a FAB | `BottomAppBar` |
| Sections of one screen | tabs: `container.NewAppTabs` (see [Layout](/docs/layout/)) |

## Navigation bar and rail

[`NavigationBar`](https://pkg.go.dev/github.com/belluikit/bellui/widget#NavigationBar)
and [`NavigationRail`](https://pkg.go.dev/github.com/belluikit/bellui/widget#NavigationRail)
take a list of items, each with a `Label` and an `Icon`, and a function that
receives the index of the tapped item. A tap also updates `Selected`, which
highlights the item. Set `Selected` yourself (then call `Refresh`) when the
destination changes some other way. The rail shows labels under its icons by
default; set `ShowLabels` to false for icons only.

{{< example file="widgets/navigation/main.go" region="bars" >}}

Place a bar at the bottom of a `container.NewBorder` and a rail at its
leading side. A common pattern is the bar on narrow windows and the rail on
wide ones; this example shows both so you can compare them.

## Top app bar and navigation drawer

{{< example file="widgets/navigation/main.go" region="top" >}}

[`TopAppBar`](https://pkg.go.dev/github.com/belluikit/bellui/widget#TopAppBar)
shows a `Title`, a leading navigation icon that calls `OnNavigation`, and
trailing `Actions`, each a
[`TopAppBarAction`](https://pkg.go.dev/github.com/belluikit/bellui/widget#TopAppBarAction)
with an icon and a function.

Give each action a `Label`. Screen readers read it as the button's name, and
it lets the action move into an overflow menu when the bar is narrow:

- When the actions would leave the title less than three button widths, the
  bar folds actions into a menu behind a ⋮ button. The menu lists each one by
  its label and icon, and choosing one calls its `OnTapped`.
- Actions fold from the last one, so put the most important first. An action
  with no `Label` never folds, and neither does one with `Pinned` set.
- A single action is never folded on its own, since its ⋮ would take the same
  room.
- On a 360 dp phone with a navigation icon and five labelled actions, the
  bar shows two actions and the ⋮.

A title that doesn't fit in the room the actions leave is cut short with an
ellipsis before the first action. Screen readers still read the whole title.
On a disabled bar the ⋮ still opens its menu, with every item disabled.

[`NavigationDrawer`](https://pkg.go.dev/github.com/belluikit/bellui/widget#NavigationDrawer)
is a side panel that you open over the content with `Show(canvas)` or
`Toggle(canvas)`, and close with `Hide()`. `IsOpen()` tells you whether it
is open. It is modal by default: the rest of the window is dimmed while it is
open, and a tap outside the drawer closes it. Tapping a destination calls
`OnChanged` and closes the drawer. When animations are on, the drawer slides
in from its edge and back out to it.

- An item with `IsDivider: true` draws a separator line. Dividers count as
  items, so indexes passed to `OnChanged` include them.
- `Header` adds content, such as an account name, above the items.

{{< example file="widgets/navigation/main.go" region="drawer" >}}

- `Side` is the edge the drawer opens against. `DrawerSideStart`, the default,
  is the left in a left-to-right layout and the right in a right-to-left one.
  `DrawerSideEnd` is the other edge.
- `Top` is the canvas y where the drawer and its dimmed background begin.
  Zero, the default, covers the whole height. Set it to open the drawer below
  a header: taps above `Top` reach the widgets there, such as the header's
  buttons, and leave the drawer open.
- `OnOpenChanged` runs each time the drawer opens or closes, whatever caused
  it: your code, a destination, a tap outside, or Escape. It runs on a change
  only, so showing an open drawer again does not call it.

`Disable()` keeps the user from choosing a destination: the rows are dimmed
and take no tap, and `OnChanged` does not run. The drawer still opens and
closes, so it never traps anyone. It also disables the widgets in `Header`.
You can call it before the drawer is first shown. See
[Disabled widgets](/docs/widgets/#disabled-widgets).

## Bottom app bar

[`BottomAppBar`](https://pkg.go.dev/github.com/belluikit/bellui/widget#BottomAppBar)
is a bar of icon actions with an optional FAB on its right. Pass `nil`
for the FAB if you do not need one.

{{< example file="widgets/bottom-bar/main.go" region="bottom" >}}

Place it at the bottom of a `container.NewBorder`, like a navigation bar.
