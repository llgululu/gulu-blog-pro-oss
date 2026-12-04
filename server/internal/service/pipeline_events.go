package service

import "strings"

// Existing names remain stable; reject typos that could never be dispatched.
func validPipelineTrigger(trigger string) bool {
	if trigger == "manual" || trigger == "login.before" || trigger == "login.after" || trigger == "login.failed" {
		return true
	}
	base := strings.TrimSuffix(strings.TrimSuffix(trigger, ".before"), ".after")
	if base == trigger {
		return false
	}
	switch base {
	case "article.create", "article.update", "article.delete", "article.status",
		"column.create", "column.update", "column.delete", "column.status", "column.directory",
		"comment.create", "comment.approval", "comment.reply", "comment.delete",
		"category.create", "category.update", "category.delete",
		"tag.create", "tag.update", "tag.delete",
		"nav_menu.create", "nav_menu.update", "nav_menu.delete", "media.upload", "media.delete":
		return trigger == base+".before" || trigger == base+".after"
	}
	return false
}
