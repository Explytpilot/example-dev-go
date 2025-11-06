package dependencies

import (
	"github.com/go-shiori/shiori/internal/config"
	"github.com/go-shiori/shiori/internal/model"
	"github.com/sirupsen/logrus"
)

type HTTPDependencies struct {
	log      *logrus.Logger
	domains  *httpDomains
	config   *config.Config
	database model.DB
}

func (d *HTTPDependencies) Logger() *logrus.Logger {
	return d.log
}

func (d *HTTPDependencies) Domains() model.DomainDependencies {
	return d.domains
}

func (d *HTTPDependencies) Config() *config.Config {
	return d.config
}

func (d *HTTPDependencies) Database() model.DB {
	return d.database
}

type httpDomains struct {
	// Regular domains
	auth      model.AuthDomain
	accounts  model.AccountsDomain
	bookmarks model.BookmarksDomain
	archiver  model.ArchiverDomain
	storage   model.StorageDomain
	tags      model.TagsDomain

	// HTTP versions of domains
	httpAuth      model.AuthDomain
	httpBookmarks model.BookmarksDomain
	httpStorage   model.StorageDomain
	httpTags      model.TagsDomain

	// Flag to switch between regular and HTTP domains
	useHTTPDomains bool
}

// Regular domain methods
func (d *httpDomains) Auth() model.AuthDomain {
	if d.useHTTPDomains && d.httpAuth != nil {
		return d.httpAuth
	}
	return d.auth
}

func (d *httpDomains) SetAuth(auth model.AuthDomain) { 
	d.auth = auth 
}

func (d *httpDomains) Accounts() model.AccountsDomain { 
	return d.accounts 
}

func (d *httpDomains) SetAccounts(accounts model.AccountsDomain) { 
	d.accounts = accounts 
}

func (d *httpDomains) Bookmarks() model.BookmarksDomain {
	if d.useHTTPDomains && d.httpBookmarks != nil {
		return d.httpBookmarks
	}
	return d.bookmarks
}

func (d *httpDomains) SetBookmarks(bookmarks model.BookmarksDomain) { 
	d.bookmarks = bookmarks 
}

func (d *httpDomains) Archiver() model.ArchiverDomain { 
	return d.archiver 
}

func (d *httpDomains) SetArchiver(archiver model.ArchiverDomain) { 
	d.archiver = archiver 
}

func (d *httpDomains) Storage() model.StorageDomain {
	if d.useHTTPDomains && d.httpStorage != nil {
		return d.httpStorage
	}
	return d.storage
}

func (d *httpDomains) SetStorage(storage model.StorageDomain) { 
	d.storage = storage 
}

func (d *httpDomains) Tags() model.TagsDomain {
	if d.useHTTPDomains && d.httpTags != nil {
		return d.httpTags
	}
	return d.tags
}

func (d *httpDomains) SetTags(tags model.TagsDomain) { 
	d.tags = tags 
}

// HTTP-specific methods
func (d *httpDomains) SetBookmarksHTTP(bookmarks model.BookmarksDomain) {
	d.httpBookmarks = bookmarks
}

func (d *httpDomains) SetAuthHTTP(auth model.AuthDomain) {
	d.httpAuth = auth
}

func (d *httpDomains) SetStorageHTTP(storage model.StorageDomain) {
	d.httpStorage = storage
}

func (d *httpDomains) SetTagsHTTP(tags model.TagsDomain) {
	d.httpTags = tags
}

func (d *httpDomains) UseHTTPDomains(enabled bool) {
	d.useHTTPDomains = enabled
}

func (d *httpDomains) IsHTTPDomainsEnabled() bool {
	return d.useHTTPDomains
}

// Constructor for HTTP dependencies
func NewHTTPDependencies(log *logrus.Logger, cfg *config.Config, db model.DB) *HTTPDependencies {
	return &HTTPDependencies{
		log:      log,
		config:   cfg,
		database: db,
		domains: &httpDomains{
			useHTTPDomains: false, // Use regular domains by default
		},
	}
}