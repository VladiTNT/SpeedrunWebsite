package components

type PageTop struct {
	Title string
}

type Page struct {
	Top     PageTop
	Content any
}
