package api

import (
	"holodex/internal/model"
	"holodex/internal/resolver"
)

// redactResolvedForVisitor reduces each resolved field to what a visitor's page draws
// (SEC-21, docs/architecture/security-perimeter.md): the other sources' values, the
// owner's choice and the file-sync markers feed the owner's controls only. It copies the
// allowed keys rather than blanking the others, so a key added later is withheld until it
// is listed here. Rows are never dropped: the pages tell "no fields" from "no values".
//
// Call it last: completeness and the tag comparison read what it removes.
func redactResolvedForVisitor(fields []resolver.ResolvedField, isOwner bool) {
	if isOwner {
		return
	}
	for i, f := range fields {
		for j, it := range f.Items {
			f.Items[j] = resolver.ResolvedValue{Value: it.Value, Sources: it.Sources, Manual: it.Manual}
		}
		fields[i] = resolver.ResolvedField{
			Canonical:      f.Canonical,
			Label:          f.Label,
			Display:        f.Display,
			Values:         f.Values,
			Items:          f.Items,
			Multi:          f.Multi,
			WinningSource:  f.WinningSource,
			AutoRegistered: f.AutoRegistered,
			EntityKind:     f.EntityKind,
			Computed:       f.Computed,
			DerivedFrom:    f.DerivedFrom,
			Filterable:     f.Filterable,
		}
	}
}

// redactTagsForVisitor drops where each of a video's tags came from, whose it is and whether
// the file has it (SEC-21): a visitor's chip is the tag's name. Every response that carries
// videos runs it, the lists through redactFileMetadataForVisitors.
func redactTagsForVisitor(tags []model.Tag, isOwner bool) {
	if isOwner {
		return
	}
	for i := range tags {
		tags[i].Source, tags[i].Written, tags[i].OnFile, tags[i].FromPeople = "", nil, nil, nil
	}
}

// redactPersonTagsForVisitor drops each of a person's tags' setting (F102 P0-10).
func redactPersonTagsForVisitor(tags []model.Tag, isOwner bool) {
	if isOwner {
		return
	}
	for i := range tags {
		tags[i].Always, tags[i].SavedFromPeople = nil, nil
	}
}
