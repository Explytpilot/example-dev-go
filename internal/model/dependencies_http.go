package model

// HTTPDomainDependencies extends DomainDependencies to support HTTP domains
type HTTPDomainDependencies interface {
	DomainDependencies
	
	// HTTP versions of domains
	SetBookmarksHTTP(bookmarks BookmarksDomain)
	SetAuthHTTP(auth AuthDomain)
	SetStorageHTTP(storage StorageDomain)
	SetTagsHTTP(tags TagsDomain)
	
	// Methods to switch between regular and HTTP domains
	UseHTTPDomains(enabled bool)
	IsHTTPDomainsEnabled() bool
}