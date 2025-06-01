# github

###############Rishu Tamhanakar

Alternative front-end for GitHub written with Go. (WIP)

[![Matrix](https://img.shields.io/matrix/github:matrix.org?label=Matrix)](https://matrix.to/#/#github:matrix.org)
[![Go Report Card](https://goreportcard.com/badge/codeberg.org/github/github)](https://goreportcard.com/report/codeberg.org/github/github)
[![Website](https://img.shields.io/website?down_color=red&down_message=offline&up_color=green&up_message=online&url=https%3A%2F%2Fgithub.app)](https://github.app)

## Features

- Lightweight - for both you and the instance host
- No JavaScript - pure HTML and CSS goodness
- No requests made to GitHub from the client side - they won't even know you made a request!
- Open source - for peer review & trustworthiness
- Save bandwidth - no JavaScript/tracking bloat loaded!

## Comparison to GitHub

Tested with PageSpeed Insights. Using ansible/ansible as a test repo.

|                     | [github](https://pagespeed.web.dev/analysis/https-gh-psf-lt-ansible/6ssup87ipo?form_factor=mobile) | [GitHub](https://pagespeed.web.dev/analysis/https-github-com-ansible-ansible/maetxu2zat?form_factor=mobile) |
| ------------------- | ---------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| Performance         | 100                                                                                                        | 81                                                                                                          |
| Requests            | 3                                                                                                          | 88                                                                                                          |
| Resource Size       | 8kb                                                                                                        | 629kb                                                                                                       |
| Time to Interactive | 0.9s                                                                                                       | 2.7s                                                                                                        |

Quite the difference, isn't it?

## Instances

### Difference between branches

The `master` branch runs on the master branch of github. This means that the instance is running a stable, tested version of github that doesn't get updated as much as `dev`. Doesn't mean they're bad, though.

`dev` instances run on the dev branch of github. This might mean they are more up-to-date than other instances, but at the same time, they might not be (instance admin might not always update their instance, no auto-updates etc.). You can get the latest and greatest straight out of Git, but you could meet on bugs and other nasty things.
| Link | Tor | Cloudflare | Country | ISP | Branch |
| -------- | -------- | ---------- | ----------- | ----- | ----- |
| [github.lunar.icu](https://github.lunar.icu) | No | No | Germany | Avoro | master |
| [gh.owo.si](https://gh.owo.si/) | [Yes](http://gh.pk47sgwhncn5cgidm7bofngmh7lc7ukjdpk5bjwfemmyp27ovl25ikyd.onion/) | No | Germany | Contabo | master |
| [github.r4fo.com](https://github.r4fo.com) | [Yes](http://github.r4focoma7gu2zdwwcjjad47ysxt634lg73sxmdbkdozanwqslho5ohyd.onion/) | No | Netherlands | Oracle | master | 
| [github.dev.projectsegfau.lt](https://github.dev.projectsegfau.lt) | [Yes](http://github.dev.pjsfkvpxlinjamtawaksbnnaqs2fc2mtvmozrzckxh7f3kis6yea25ad.onion/) | No | India | Airtel | dev |
| [gh.phreedom.club](https://gh.phreedom.club/) | No | No | Iceland | Flokinet | dev |
| [github.ducks.party](https://github.ducks.party) | No | No | Netherlands | Timeweb | dev |
| [github.projectsegfau.lt](https://github.projectsegfau.lt) | [Yes](http://github.pjsfkvpxlinjamtawaksbnnaqs2fc2mtvmozrzckxh7f3kis6yea25ad.onion/) | No | GeoDNS (Germany/USA/India) | Avoro/Racknerd/Airtel | master |
| [github.hyperreal.coffee](https://gh.hyperreal.coffee) | No | No | USA | Linode | master |
| [g.opnxng.com](https://g.opnxng.com/) | No | No | Singapore | Vultr | master |

Have an instance you want on the list? Make an issue or PR!

You can find a json-list of the same in [github/github-instances](https://codeberg.org/github/github-instances).

### Instance rules

These are the rules an instance must follow to be in our official instance list.

Most of these rules have been copied from the [invidious project](https://docs.invidious.io/instances).

- Instance MUST have been updated in the last month.
- Instances using any EXTERNAL DDoS Protection / MITM / Anti-Bot protection MUST be marked as such.
- Instances MUST NOT use any sort of web analytics
- Instances MUST NOT serve ads
- Instances MUST NOT restrict or disallow the access / usage to any natural person (eg. a country's IP range MUST NOT be blocked, access by a natural person MUST NOT be disallowed for arbirary reason) - this rule doesn't apply to juridical persons.

These rules may change at any time, we will inform the current hosters in the list, and give them 2 weeks so they can correct it

## Setup

See [github.app/docs](https://github.app/docs) for information about setting up github.

## Scraping

github utilizes scraping powered by [Colly](http://go-colly.org/) to retrieve information from GitHub for everything except the explore page. By default, github uses Chrome on Windows 10 as the user agent, but you can change it by setting the `github user` environment variable.

## Funding

Our domain [github.app](https://github.app) is funded by the [Project Segfault](https://projectsegfau.lt) team, which is our only expense other than blood, sweat and tears. So, if you'd like to donate to github, you can donate it to your favourite instance host or [Project Segfault](https://projectsegfau.lt/donate).

## DMCA/Legal notice

All content shown on a github instance is from GitHub. Any issues with content shown on a github instance need to be reported to GitHub, not the instance host's internet or domain provider.

GitHub is a registered trademark of GitHub, Inc. github is not affiliated with GitHub, Inc.


###############TRADEMARK BY RISHU
