package server

import (
	"log"
	"os"
	"time"

	"github.com/hinst/go-gophers"
	"github.com/hinst/go-gophers/file_mode"
	"github.com/hinst/hinst-website/server/base"
	"github.com/hinst/hinst-website/server/db_objects"
	"golang.org/x/text/language"
)

type webStaticGoals struct {
	folder             string
	db                 *database
	renderer           *webHtmlGoals
	formatHtmlDuration time.Duration
}

func (me *webStaticGoals) init(db *database, folder string) {
	me.db = db
	me.folder = folder
	me.renderer = new(webHtmlGoals)
	me.renderer.db = db
}

func (me *webStaticGoals) run() {
	gophers.AssertError(os.MkdirAll(me.folder, file_mode.USER_RWX))
	me.deleteOldFiles()
	gophers.AssertError(os.CopyFS(me.folder+"/static", os.DirFS("pages/static")))
	for _, lang := range base.SupportedLanguages {
		me.generate(lang)
	}
	log.Printf("Total duration of formatHtml() calls: %v", me.formatHtmlDuration)
}

func (me *webStaticGoals) deleteOldFiles() {
	for _, file := range gophers.AssertResultError(os.ReadDir(me.folder)) {
		var filePath = me.folder + "/" + file.Name()
		var isPreserved = staticFilesUpdate{}.checkPreservedFile(file.Name())
		if !isPreserved {
			gophers.AssertError(os.RemoveAll(filePath))
		}
	}
}

func (me *webStaticGoals) generate(lang language.Tag) {
	var path = me.folder + me.getLanguagePath(lang)
	gophers.AssertError(os.MkdirAll(path, file_mode.USER_RWX))

	var goals = me.db.getGoals()
	me.generateIndexes(lang, goals)
	var goalsPath = path + "/personal-goals"
	gophers.AssertError(os.MkdirAll(goalsPath, file_mode.USER_RWX))
	for _, goal := range goals {
		me.generateGoal(lang, goalsPath, goal)
	}
}

func (me *webStaticGoals) generateIndexes(lang language.Tag, goals []db_objects.GoalRow) {
	path := me.folder + me.getLanguagePath(lang)
	gophers.AssertError(os.MkdirAll(path+"/diary", file_mode.USER_RWX))
	gophers.WriteTextFile(path+"/index.html", me.formatHtml(me.renderer.renderProfilePage(lang)))
	gophers.WriteTextFile(path+"/diary/index.html", me.formatHtml(me.renderer.renderDiaryPage(lang, goals)))
}

func (me *webStaticGoals) generateGoal(lang language.Tag, goalsPath string, goal db_objects.GoalRow) {
	var goalPageText = me.renderer.renderGoalPage(lang, goal.Id)
	gophers.WriteTextFile(
		goalsPath+"/"+gophers.GetStringFromInt64(goal.Id)+".html",
		me.formatHtml(goalPageText))

	var path = goalsPath + "/" + gophers.GetStringFromInt64(goal.Id)
	gophers.AssertError(os.MkdirAll(path, file_mode.USER_RWX))
	var posts = me.db.getPostsOfGoal(goal.Id, false)
	for _, post := range posts {
		me.generateGoalPost(lang, goalsPath, goal.Id, post.DateTime)
	}
}

func (me *webStaticGoals) generateGoalPost(lang language.Tag, goalsPath string, goalId int64, postDateTime int64) {
	var dateTime = time.Unix(postDateTime, 0)
	var postPageText = me.renderer.renderGoalPostPage(lang, goalId, dateTime)
	var postFilePath = goalsPath + "/" + gophers.GetStringFromInt64(goalId) + "/"
	gophers.WriteTextFile(
		postFilePath+gophers.GetStringFromInt64(postDateTime)+".html",
		me.formatHtml(postPageText))

	var imageCount = me.db.getGoalPostImageCount(goalId, time.Unix(postDateTime, 0))
	for imageIndex := range imageCount {
		me.generateGoalPostImage(goalId, postDateTime, imageIndex)
	}
}

func (me *webStaticGoals) generateGoalPostImage(goalId int64, postDateTime int64, imageIndex int) {
	var image = me.db.getGoalPostImage(goalId, time.Unix(postDateTime, 0), imageIndex)

	if image == nil {
		return // should not happen based on imageCount
	}
	var path = me.folder + "/personal-goals/image/" + gophers.GetStringFromInt64(goalId) + "/" +
		gophers.GetStringFromInt64(postDateTime)
	gophers.AssertError(os.MkdirAll(path, file_mode.USER_RWX))
	path += "/" + gophers.GetStringFromInt(imageIndex) + ".jpg"
	if gophers.CheckFileExists(path) {
		return // already saved
	}
	gophers.WriteBytesFile(path, image.File)
}

func (webStaticGoals) getLanguagePath(lang language.Tag) string {
	if lang == language.English {
		return ""
	}
	return "/" + lang.String()
}

func (webStaticGoals) getPublicUrl(row *db_objects.GoalPostRow, lang language.Tag) string {
	return webStaticGoals{}.getPublicBaseUrl() + webStaticGoals{}.getLanguagePath(lang) + "/personal-goals/" +
		gophers.GetStringFromInt64(row.GoalId) + "/" +
		gophers.GetStringFromInt64(row.DateTime) + ".html"
}

func (webStaticGoals) getPublicBaseUrl() string {
	return gophers.ReadEnvVar("PUBLIC_URL", default_public_url)
}

func (me *webStaticGoals) formatHtml(text string) string {
	var start = time.Now()
	var result = gophers.AssertResultError(formatHtml(text))
	me.formatHtmlDuration += time.Since(start)
	return result
}
