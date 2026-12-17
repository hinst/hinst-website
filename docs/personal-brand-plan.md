# Alexander Savinykh — personal website plan

## Goal

Make the homepage at [hinst.github.io](https://hinst.github.io/) a professional introduction for employers, recruiters and engineering managers. A visitor should be able to identify Alexander's specialties, inspect two real projects and find a way to get in touch. Keep the personal diary one click away.

## Architecture decision

**Use Go-generated static HTML for the professional site and keep the existing React diary.** Continue generating static diary pages as well. The professional pages must work on GitHub Pages when the home lab and its API are offline.

| Location | Purpose | Implementation |
| --- | --- | --- |
| `/` | Professional homepage | Go templates |
| `/#projects`, `/#contact` | Homepage sections | HTML anchors |
| `/diary/` | Journal selection | Existing Go journal list template |
| `/personal-goals/...` | Existing journal and article links | Existing static pages, unchanged URLs |
| `/dynamic/#/` | Interactive journal selection | Existing React homepage |
| `/dynamic/#/...` | Journal browsing, search, settings and administration | Existing React routes |

Apply the existing language path conventions to static pages. Keep the existing React hash routes. Link from the React menu to the static professional homepage with a regular link, leaving the diary's internal Home button behavior intact.

Keep profile and project copy in version-controlled files under `backend/pages/content/`, separate from the diary database. Reuse the Go page wrapper and existing TypeScript for theme, language and menu interactions. Add React components to professional pages only if a future feature warrants them.

## Homepage

### Introduction

**Alexander Savinykh**  
Full-Stack Developer · AI Automation Specialist · DevOps Engineer

Suggested opening copy

> I build web applications, automate workflows with AI, and run the infrastructure behind my projects. This site is one example. Its publishing pipeline runs on a single-board computer in my home lab.

Link to [GitHub](https://github.com/hinst) and a verified professional contact channel. Include LinkedIn or a CV when available.

### Expertise and selected projects

Use short descriptions of full-stack development, AI automation and DevOps. Follow them with two project cards that explain what Alexander built, a technical decision and its practical benefit. Link each card to its source.

| Project | What to highlight |
| --- | --- |
| [Personal Website](https://github.com/hinst/hinst-website) | React and TypeScript diary, Go API, PostgreSQL and automated multilingual publishing. Explain how AI-assisted translation and title generation feed the static site. |
| [Orange Pi Kubernetes](https://github.com/hinst/orange-pi-kubernetes) | Single-node K3s on an Orange Pi Zero 2W, ARM64 containers, Helmfile deployments, backups, Uptime Kuma monitoring and n8n recovery workflows. |

Connect the projects with a short explanation of how the home lab runs the website backend and scheduled publishing jobs while GitHub Pages serves the generated site. Keep operational details such as private addresses and credentials out of public content.

### Diary

Include a compact link to **Personal Diary** and name both journals, **Coding Journey** and **Riding Two Wheels**. Reuse the existing journal cards and images on the diary index. Keep the homepage focused on professional work.

## Visual style

Preserve the current Minstyle design, avatar, compact spacing, hamburger menu, responsive cards and light, dark and system themes. Use `frontend/src/css/minstyle.css` as the reference and the matching `backend/pages/static/css/minstyle.css` for generated pages. Keep custom layout rules in the site stylesheet. Reuse `ms-card`, `ms-border`, `ms-bg-light` and `ms-btn ms-outline`.

## Implementation sequence

### 1. Separate the homepage and diary

- [ ] In `backend/server/webHtmlGoals.go`, give the current journal-list renderer a diary-specific name and update its callers.
- [ ] Update `backend/server/webStaticGoals.go` and the generation entry point so each language gets a professional index and a diary index. Ensure only one renderer writes each output file.
- [ ] Update the shared static header and menu with Home, Projects, Diary and Contact links. Preserve language selection and existing utilities.
- [ ] Check journal and article navigation so visitors can return to the diary index. Add the professional homepage link to the React menu.

### 2. Build the professional homepage

- [ ] Prepare English, German and Russian copy and confirm the public contact details.
- [ ] Add a Go profile renderer and a homepage template under `backend/pages/html/templates/`. Keep the introduction, expertise, projects, diary and contact on one page for the first release.
- [ ] Add page titles, descriptions, canonical URLs, language alternatives and social sharing metadata. Verify sitemap coverage.

### 3. Verify before publishing

- [ ] Generate the site into a disposable output directory. Compare journal, article and image paths with the previous output.
- [ ] Check all language variants, menu links, browser navigation and direct visits to old bookmarks.
- [ ] Confirm the professional content is present in the generated HTML and readable with JavaScript disabled and the API offline.
- [ ] Check mobile and desktop layouts, keyboard navigation and all theme settings.
- [ ] Smoke-test the React diary, search, settings and administrator tools. Confirm that professional pages require no duplicate React implementation.

## Later additions

Add professional experience, a downloadable CV and project case studies when the material is ready. Consider an interactive AI automation demonstration if it helps employers evaluate the work. Introduce separate project or About pages when their content outgrows the homepage.
