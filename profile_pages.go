package main

// Keep existing page IDs stable for Mesh and the keyboard shortcuts.
const (
	vpnPage   = 1
	proxyPage = 8
	v2rayPage = 9
	otherPage = 10
)

const sitesPage = 13

var navOrder = [...]int{0, vpnPage, 2, routingPage, accessPage, sitesPage, 3, 4, 5, 6, 7}

func navIndex(page int) int {
	if profilePage(page) {
		page = vpnPage
	}
	for i, id := range navOrder {
		if id == page {
			return i
		}
	}
	return 0
}

func profilePage(page int) bool { return page == v2rayPage || page == proxyPage || page == otherPage }

func (i item) category() int {
	switch i.kind {
	case "HTTP", "HTTPS", "SOCKS", "SOCKS4", "SOCKS5":
		return proxyPage
	case "VLESS", "VMESS", "TROJAN", "SHADOWSOCKS":
		return v2rayPage
	default:
		return otherPage
	}
}

func (m *model) goPage(page int) {
	if m.page != page && profilePage(page) {
		m.filter = ""
		m.starred = false
		m.selected = nil
		m.pos = 0
	}
	if profilePage(page) {
		m.categoryPage = page
	}
	if page != routingPage {
		m.choose = false
	}
	if page == accessPage {
		m.clientsOpen = false
		m.clientMonitor = clientMonitor{}
		m.groupPanel = groupPanel{}
		m.securityPanel = securityPanel{}
		m.servicePanel = servicePanel{}
		m.reloadAccess(0)
	}
	m.page = page
}

func (m model) categories() []int {
	ids := []int{v2rayPage, proxyPage}
	for _, it := range m.items {
		if it.category() == otherPage {
			return append(ids, otherPage)
		}
	}
	return ids
}
func (m model) categoryIndex() int {
	for j, id := range m.categories() {
		if id == m.categoryPage {
			return j
		}
	}
	return 0
}
func (m *model) openCategory(index int) {
	ids := m.categories()
	if index < 0 || index >= len(ids) {
		return
	}
	m.goPage(ids[index])
	m.focus = true
}
func categoryHeight(h int) int {
	if h >= 13 {
		return 3
	}
	return 1
}
