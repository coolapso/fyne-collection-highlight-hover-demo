package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type FocuseableGridWrap struct {
	widget.GridWrap
	OnNavigated func(widget.GridWrapItemID)
}

func NewFocuseableGridWrap(length func() int, createItem func() fyne.CanvasObject, updateItem func(widget.GridWrapItemID, fyne.CanvasObject)) *FocuseableGridWrap {
	grid := &FocuseableGridWrap{}
	grid.Length = length
	grid.CreateItem = createItem
	grid.UpdateItem = updateItem
	grid.ExtendBaseWidget(grid)
	return grid
}

func NewGrid() *FocuseableGridWrap {
	return NewFocuseableGridWrap(
		func() int {
			return 3
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(i widget.GridWrapItemID, o fyne.CanvasObject) {
			labels := []fyne.CanvasObject{
				container.NewStack(widget.NewLabel("A")),
				container.NewStack(widget.NewLabel("B")),
				container.NewStack(widget.NewLabel("C")),
			}

			for _, l := range labels {
				l = o.(*fyne.Container)
				l.Refresh()
			}
		},
	)
}

var tableData = [][]string{[]string{"top left", "top right"},
	[]string{"bottom left", "bottom right"}}

var listData = []string{"a", "string", "list"}

var gridItems = []string{"A", "B", "C"}

func main() {
	a := app.NewWithID("foo")
	w := a.NewWindow("bar")
	w.SetContent(widget.NewCard("foo", "bar", nil))

	grid := NewFocuseableGridWrap(
		func() int {
			return len(gridItems)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("template")
		},
		func(i widget.GridWrapItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(gridItems[i])
		},
	)
	grid.OnHighlighted = func(id widget.GridWrapItemID) {
		fmt.Println("grid item", id, "highlighted")
	}

	grid.OnHovered = func(id widget.GridWrapItemID) {
		fmt.Println("grid item", id, "hovered")
	}

	tree := widget.NewTree(
		func(id widget.TreeNodeID) []widget.TreeNodeID {
			switch id {
			case "":
				return []widget.TreeNodeID{"a", "b", "c"}
			case "a":
				return []widget.TreeNodeID{"a1", "a2"}
			}
			return []string{}
		},
		func(id widget.TreeNodeID) bool {
			return id == "" || id == "a"
		},
		func(branch bool) fyne.CanvasObject {
			if branch {
				return widget.NewLabel("Branch template")
			}
			return widget.NewLabel("Leaf template")
		},
		func(id widget.TreeNodeID, branch bool, o fyne.CanvasObject) {
			text := id
			if branch {
				text += " (branch)"
			}
			o.(*widget.Label).SetText(text)
		},
	)

	tree.OnHighlighted = func(id widget.TreeNodeID) {
		fmt.Println("Tree item", id, "highlighted")
	}

	tree.OnHovered = func(id widget.TreeNodeID) {
		fmt.Println("Tree item", id, "hovered")
	}

	table := widget.NewTable(
		func() (int, int) {
			return len(tableData), len(tableData[0])
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("wide content")
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(tableData[i.Row][i.Col])
		},
	)
	table.OnHighlighted = func(id widget.TableCellID) {
		fmt.Println("table cell", id, "highlighted")
	}

	table.OnHovered = func(id widget.TableCellID) {
		fmt.Println("table cell", id, "hovered")
	}

	list := widget.NewList(
		func() int {
			return len(listData)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("template")
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(listData[i])
		})

	list.OnHighlighted = func(id widget.ListItemID) {
		fmt.Println("list item", id, "highlighted")
	}

	list.OnHovered = func(id widget.ListItemID) {
		fmt.Println("list item", id, "hovered")
	}

	content := container.New(layout.NewGridLayout(2), grid, tree, table, list)
	w.SetContent(content)
	w.Resize(fyne.NewSize(1280, 720))
	w.ShowAndRun()
}
