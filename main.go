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

func newItemData() []string {
	var listData []string
	for i := range 1000 {
		listData = append(listData, fmt.Sprintf("Item %d", i))
	}

	return listData
}

func NewFocuseableGridWrap(length func() int, createItem func() fyne.CanvasObject, updateItem func(widget.GridWrapItemID, fyne.CanvasObject)) *FocuseableGridWrap {
	grid := &FocuseableGridWrap{}
	grid.Length = length
	grid.CreateItem = createItem
	grid.UpdateItem = updateItem
	grid.ExtendBaseWidget(grid)
	return grid
}

func (g *FocuseableGridWrap) TypedKey(event *fyne.KeyEvent) {
	switch event.Name {
	case fyne.KeyH:
		g.Highlight(500)
	default:
		g.GridWrap.TypedKey(event)
	}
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

type FocuseableList struct {
	widget.List
}

func (l *FocuseableList) TypedKey(event *fyne.KeyEvent) {
	switch event.Name {
	case fyne.KeyEnd:
		l.ScrollToBottom()
	case fyne.KeyHome:
		l.ScrollToTop()
	default:
		l.List.TypedKey(event)
	}
}

func NewFocuseableList(length func() int, createItem func() fyne.CanvasObject, updateItem func(widget.ListItemID, fyne.CanvasObject)) *FocuseableList {
	list := &FocuseableList{}
	list.Length = length
	list.CreateItem = createItem
	list.UpdateItem = updateItem
	list.ExtendBaseWidget(list)
	return list
}

func main() {
	a := app.NewWithID("foo")
	w := a.NewWindow("bar")
	w.SetContent(widget.NewCard("foo", "bar", nil))

	gridData := newItemData()
	grid := NewFocuseableGridWrap(
		func() int {
			return len(gridData)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("template")
		},
		func(i widget.GridWrapItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(gridData[i])
		},
	)
	grid.OnHighlighted = func(id widget.GridWrapItemID) {
		fmt.Println("grid item", id, "highlighted")
	}
	gridHighlightButton := widget.NewButton("Highlight", func() {
		w.Canvas().Focus(grid)
		grid.Highlight(500)
	})
	gridWButton := container.NewBorder(gridHighlightButton, nil, nil, nil, grid)

	tree := widget.NewTree(
		func(id widget.TreeNodeID) []widget.TreeNodeID {
			switch id {
			case "":
				return []widget.TreeNodeID{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z"}
			case "a":
				return []widget.TreeNodeID{"a1", "a2"}
			case "b":
				return []widget.TreeNodeID{"b1", "b2"}
			case "n":
				return []widget.TreeNodeID{"n1", "n2", "n3", "n4"}
			case "n1":
				return []widget.TreeNodeID{"n1-1", "n1-2"}
			case "n1-1":
				return []widget.TreeNodeID{"n1-1-alpha"}
			case "z":
				return []widget.TreeNodeID{"z1", "z2"}
			}
			return []widget.TreeNodeID{}
		},
		func(id widget.TreeNodeID) bool {
			switch id {
			case "", "a", "b", "n", "n1", "n1-1", "z":
				return true
			}
			return false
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
	treeHighlightButton := widget.NewButton("Highlight", func() {
		w.Canvas().Focus(tree)
		tree.Highlight("n1-1-alpha")
	})
	treeScrollToButton := widget.NewButton("Scroll to", func() {
		w.Canvas().Focus(tree)
		tree.ScrollTo("n1-1-alpha")
	})
	treeButtons := container.NewHBox(treeHighlightButton, treeScrollToButton)
	treeWButton := container.NewBorder(treeButtons, nil, nil, nil, tree)

	tree.OnHighlighted = func(id widget.TreeNodeID) {
		fmt.Println("Tree item", id, "highlighted")
	}

	// tree.OnHovered = func(id widget.TreeNodeID) {
	// 	fmt.Println("Tree item", id, "hovered")
	// }

	table := widget.NewTableWithHeaders(
		func() (int, int) { return 500, 150 },
		func() fyne.CanvasObject {
			return widget.NewLabel("Cell 000, 000")
		},
		func(id widget.TableCellID, cell fyne.CanvasObject) {
			label := cell.(*widget.Label)
			switch id.Col {
			case 0:
				label.SetText("A longer cell")
			default:
				label.SetText(fmt.Sprintf("Cell %d, %d", id.Row+1, id.Col+1))
			}
		})
	table.SetColumnWidth(0, 102)
	table.SetRowHeight(2, 50)
	tableButton := widget.NewButton("Highlight", func() {
		w.Canvas().Focus(table)
		table.Highlight(widget.TableCellID{Row: 2000, Col: 2000})
	})
	tableWButton := container.NewBorder(tableButton, nil, nil, nil, container.NewScroll(table))

	table.OnHighlighted = func(id widget.TableCellID) {
		fmt.Println("table cell", id, "highlighted")
	}

	listData := newItemData()
	list := NewFocuseableList(
		func() int {
			return len(listData)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("template")
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(listData[i])
		},
	)
	listButton := widget.NewButton("Highlight", func() {
		w.Canvas().Focus(list)
		list.Highlight(500)
	})
	listWButton := container.NewBorder(listButton, nil, nil, nil, list)

	list.OnHighlighted = func(id widget.ListItemID) {
		fmt.Println("list item", id, "highlighted")
	}

	// content := container.New(layout.NewGridLayout(2), grid, tree, container.NewScroll(table), list)
	content := container.New(layout.NewGridLayout(2), gridWButton, treeWButton, tableWButton, listWButton)
	w.SetContent(content)
	w.Resize(fyne.NewSize(1280, 720))
	w.ShowAndRun()
}
