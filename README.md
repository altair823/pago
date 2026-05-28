# Pago

Pago는 Markdown으로 쓴 블로그 글, 프로젝트, 케이스 스터디, 이력서를 정적 HTML 사이트로 출판하는 Go 기반 CLI 도구입니다.

> [!WARNING]
> 아직은 초기 개발 단계입니다. 지금 저장소에는 실행 가능한 최소 Go 프로그램만 들어 있고, README는 `docs/pago_requirements_ko_updated.md`의 제품 방향과 MVP 범위를 바탕으로 작성되어 있습니다.

## Pago가 만들고 싶은 경험

많은 정적 사이트 생성기(SSG)는 글을 HTML로 바꾸는 데 집중합니다. Pago는 거기서 한 걸음 더 나아가, 개인 사이트에서 자주 필요한 글과 작업물을 처음부터 함께 다루려고 합니다.

Pago가 중요하게 보는 것은 다음 세 가지입니다.

- 블로그 글과 포트폴리오 프로젝트를 같은 Markdown 흐름 안에서 관리하기
- 프로젝트, 글, 케이스 스터디, 이력서가 서로 자연스럽게 연결되기
- 초보자도 고치기 쉬운 오류 메시지와 `pago check` 같은 품질 점검 도구 제공하기

즉, Pago는 "Hugo보다 빠른 SSG"가 아니라 "개인 포트폴리오를 잘 출판하도록 도와주는 Markdown SSG"를 목표로 합니다.

## 목표 사용 흐름

v0.1에서 목표로 하는 기본 사용 흐름은 아래와 같습니다.

```bash
pago init my-site
cd my-site

pago new post "Hello Pago"
pago new project "Pago"

pago check
pago build
pago serve
```

`pago build`는 배포 가능한 `public/` 디렉터리를 만들고, `pago serve`는 로컬에서 사이트를 미리 볼 수 있게 합니다. `pago check`는 빌드 가능 여부뿐 아니라 깨진 내부 링크, 누락된 프로젝트 설명, 중복 URL 같은 문제를 사람이 읽기 쉬운 메시지로 알려주는 명령이 될 예정입니다.

## 어떤 사이트를 만들 수 있나요?

`pago init`으로 생성될 사이트는 대략 이런 구조를 가집니다.

```text
my-site/
  pago.yaml
  content/
    posts/
      hello-pago.md
    projects/
      pago.md
    pages/
      about.md
  layouts/
    base.html
    home.html
    single.html
    list.html
    project.html
    partials/
      head.html
      header.html
      footer.html
  static/
    css/
      site.css
    images/
  public/
```

콘텐츠는 Markdown과 YAML Front Matter로 작성합니다.

```markdown
---
title: "Go로 정적 사이트 생성기 만들기"
date: 2026-05-28
slug: "building-a-static-site-generator-in-go"
tags:
  - go
  - static-site-generator
summary: "Pago 프로젝트를 시작하면서 정리한 Go 기반 SSG 설계 노트입니다."
related_projects:
  - pago
---

본문은 여기부터 Markdown으로 작성합니다.
```

프로젝트도 같은 방식으로 관리합니다.

```markdown
---
title: "Pago"
summary: "Go로 만든 개인 블로그/포트폴리오용 정적 사이트 생성기"
role: "Creator"
period: "2026"
stack:
  - Go
  - Markdown
  - html/template
links:
  github: "https://github.com/example/pago"
  demo: "https://example.com/projects/pago/"
featured: true
related_posts:
  - building-a-static-site-generator-in-go
---

## Overview

Pago는 블로그와 포트폴리오를 함께 출판하기 위한 Markdown-first SSG입니다.
```

## 핵심 기능 계획

| 기능 | 설명 | 목표 |
|---|---|---|
| Markdown 콘텐츠 | `.md` 파일과 YAML Front Matter를 읽어 HTML로 변환 | v0.1 |
| 포트폴리오 컬렉션 | `posts`, `projects`, `pages`를 기본 컬렉션으로 지원 | v0.1 |
| Pretty URL | `/blog/hello/`를 `public/blog/hello/index.html`로 생성 | v0.1 |
| Go 템플릿 | 표준 `html/template` 기반 레이아웃과 partial 지원 | v0.1 |
| 태그와 카테고리 | 블로그 글을 태그/카테고리별 페이지로 묶기 | v0.1 |
| RSS와 사이트맵 | `rss.xml`, `sitemap.xml` 생성 | v0.1 |
| 로컬 서버 | `pago serve`로 build 후 HTTP 서버 실행, 파일 변경 시 재빌드 | v0.1 |
| 콘텐츠 점검 | `pago check`로 중복 URL, 내부 링크, 프로젝트 메타데이터 검사 | v0.1 |
| 케이스 스터디 | 프로젝트의 문제, 과정, 결과를 긴 글로 정리 | v0.2 |
| 이력서 페이지 | `content/resume.md` 기반 이력서 페이지 생성 | v0.2 |

## CLI 명령 계획

| 명령 | 설명 | 상태 |
|---|---|---|
| `pago version` | 버전, commit, build date 출력 | 예정 |
| `pago init [dir]` | 새 Pago 사이트 구조 생성 | 예정 |
| `pago new post "title"` | 새 블로그 글 생성 | 예정 |
| `pago new project "title"` | 새 프로젝트 문서 생성 | 예정 |
| `pago build` | 정적 사이트를 `public/`에 생성 | 예정 |
| `pago serve` | 로컬 서버 실행 및 watch rebuild | 예정 |
| `pago clean` | 출력 디렉터리 안전 삭제 | 예정 |
| `pago check` | 설정, 콘텐츠, 링크, 포트폴리오 품질 검사 | 예정 |

현재 실행 가능한 명령은 개발용 엔트리포인트입니다.

```bash
go run ./cmd/pago
```

## 설계 원칙

Pago는 기능을 많이 넣는 것보다, 개인 사이트를 안정적으로 만들고 유지하는 경험을 우선합니다.

- Markdown-first: 콘텐츠는 Markdown과 YAML Front Matter로 관리합니다.
- Portfolio-aware: 프로젝트를 블로그 글과 같은 1급 콘텐츠로 다룹니다.
- Guide more, configure less: 좋은 기본값과 점검 도구로 결정 피로를 줄입니다.
- Friendly diagnostics: 오류 메시지는 파일, 원인, 해결 힌트를 함께 보여줍니다.
- Korean-first defaults: 한국어 날짜 예시, 한글 slug 정책, Asia/Seoul 예시를 문서에 포함합니다.
- Open-source quality: 테스트, CI, 릴리스, 문서를 프로젝트의 일부로 봅니다.

초기 버전에서 하지 않을 일도 분명히 정해 둡니다. 플러그인 시스템, 완전한 다국어 사이트, 이미지 최적화 파이프라인, Sass/JS 번들링, GUI CMS, PDF 이력서 생성은 v0.x 범위에 포함하지 않습니다.

## 개발하기

필요한 도구는 Go입니다. 현재 `go.mod`는 Go 1.26.3을 기준으로 시작되어 있습니다.

```bash
go run ./cmd/pago
go test ./...
```

아직 본격 기능이 들어오기 전이라 테스트는 많지 않습니다. 기능을 추가할 때는 파서, URL 생성, 템플릿 렌더링, 빌드 결과를 작은 단위로 검증하는 방향을 우선합니다.

## 로드맵

1. 프로젝트 골격: CLI 엔트리포인트, 버전 명령, 기본 CI
2. 최소 빌드: Markdown 1개를 HTML 1개로 변환
3. 포트폴리오 콘텐츠 모델: posts/projects/pages, 홈, 목록 페이지
4. 블로그 기능: 태그, 카테고리, 페이지네이션, RSS, sitemap
5. 포트폴리오 차별화: featured projects, 글-프로젝트 연결, `pago check`
6. 개발 서버: `pago serve`, watch, debounce, 재빌드 오류 처리
7. 첫 릴리스: 문서, 라이선스, changelog, GoReleaser
