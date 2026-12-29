package backend

import (
	"errors"
	"fmt"

	"webtyp.com/cloudflareapi"
	"webtyp.com/publicsite"
)

// PublishedFromBinding is the plain value the site's Worker keeps with the name of the copy of the app that published
// it last: the next publish from another copy is refused until that copy takes the site over.
const PublishedFromBinding = "PUBLISHED_FROM"

// WorkerPublisher publishes the public website to a Cloudflare Worker that serves only files, on the site's domains.
// Only the files the account does not hold yet travel, and Cloudflare keeps every earlier version.
//
//	m.WithPublisher(backend.WorkerPublisher{
//		Client: cloudflareapi.New(token), AccountID: account, WorkerName: "clinic-site",
//		Domains: []string{"example.com", "www.example.com"}, CopyName: "office-server",
//	}, stylesheet)
type WorkerPublisher struct {
	Client     *cloudflareapi.Client // authenticated with a token that may edit the account's Workers
	AccountID  string
	WorkerName string // the Worker that serves the site, created on the first publish, e.g. "clinic-site"
	// Domains are the site's hostnames: the first serves it and the others redirect to it. None serves it on its
	// workers.dev address.
	Domains  []string
	CopyName string // this copy of the app, e.g. "office-server"
	// TakesOverFrom names the copy that published the site until now, to take the site over from it on purpose;
	// empty publishes only a site that is new or already this copy's.
	TakesOverFrom string
}

// Errors of a WorkerPublisher built without what it needs.
var (
	ErrNoCloudflareClient = errors.New("publicsite/backend: the Worker publisher has no Cloudflare client")
	ErrNoCopyName         = errors.New("publicsite/backend: the Worker publisher does not name this copy of the app")
)

// Publish replaces the site's files with files, unless another copy of the app published it last and this one does
// not take it over (publicsite.ErrSiteOwnedByAnotherCopy).
func (w WorkerPublisher) Publish(files []publicsite.Artifact, message string) (publicsite.Publication, error) {
	switch {
	case w.Client == nil:
		return publicsite.Publication{}, ErrNoCloudflareClient
	case w.CopyName == "":
		return publicsite.Publication{}, ErrNoCopyName
	}
	owner, found, err := w.Client.ReadTextBinding(w.AccountID, w.WorkerName, PublishedFromBinding)
	if err != nil {
		return publicsite.Publication{}, err
	}
	if found && owner != w.CopyName && owner != w.TakesOverFrom {
		return publicsite.Publication{}, fmt.Errorf("%w (%s)", publicsite.ErrSiteOwnedByAnotherCopy, owner)
	}
	siteFiles := make([]cloudflareapi.File, len(files))
	for i, f := range files {
		siteFiles[i] = cloudflareapi.File{Path: f.Path, Content: f.Content}
	}
	var serving, redirected []string
	if len(w.Domains) > 0 {
		serving, redirected = w.Domains[:1], w.Domains[1:]
	}
	address, err := w.Client.DeployStaticSite(cloudflareapi.StaticSite{
		AccountID:         w.AccountID,
		WorkerName:        w.WorkerName,
		Files:             siteFiles,
		Domains:           serving,
		RedirectedDomains: redirected,
		Bindings:          []cloudflareapi.Binding{cloudflareapi.TextBinding(PublishedFromBinding, w.CopyName)},
		Message:           message,
	})
	if err != nil {
		return publicsite.Publication{}, err
	}
	return publicsite.Publication{Destination: address, PublishedFrom: w.CopyName}, nil
}
