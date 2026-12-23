// Package backend provides the server-only static site publisher (sitepub) for webtyp.com/publicsite.
// Never imported by browser code.
package backend

import (
	"webtyp.com/publicsite"
	"webtyp.com/sitepub"
)

// GitPublisher publishes generated publicsite artifacts to a Git repository using webtyp/sitepub.
type GitPublisher struct {
	WorkDir string
	Branch  string
	SiteDir string
	Author  sitepub.Author
	Log     func(...any)
}

// Publish writes files to the working copy and pushes them to repoURL via sitepub.
func (g *GitPublisher) Publish(repoURL string, files []publicsite.Artifact, message string) error {
	pub, err := sitepub.New(sitepub.Config{
		RepoURL: repoURL,
		WorkDir: g.WorkDir,
		Branch:  g.Branch,
		SiteDir: g.SiteDir,
		Author:  g.Author,
	})
	if err != nil {
		return err
	}
	if g.Log != nil {
		pub.SetLog(g.Log)
	}
	spFiles := make([]sitepub.File, len(files))
	for i, f := range files {
		spFiles[i] = sitepub.File{Path: f.Path, Content: f.Content}
	}
	_, err = pub.Publish(spFiles, message)
	return err
}
