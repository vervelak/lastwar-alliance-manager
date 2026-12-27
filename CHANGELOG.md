# Changelog

## [1.1.1](https://github.com/vervelak/lastwar-alliance-manager/compare/v1.1.0...v1.1.1) (2026-12-27)


### Bug Fixes

* **build:** bump Go directive to 1.26.12 for GO-2026-7052 ([28b9bf3](https://github.com/vervelak/lastwar-alliance-manager/commit/28b9bf3952c3f9f2a033fa402caf6cb67d741efd))
* **gosec:** bind migration column name and use unique OCR temp file ([9ecbb1d](https://github.com/vervelak/lastwar-alliance-manager/commit/9ecbb1dd7965d620968d2e62baa78a104e9cce8c))

## [1.1.0](https://github.com/vervelak/lastwar-alliance-manager/compare/v1.0.2...v1.1.0) (2026-11-30)


### Features

* configurable, bounded rank-boost cap ([11a0c70](https://github.com/vervelak/lastwar-alliance-manager/commit/11a0c704dae90b9b9c532ac563cac0f265163c53))


### Bug Fixes

* **auth:** surface real login error instead of masking as bad credentials ([#86](https://github.com/vervelak/lastwar-alliance-manager/issues/86)) ([82aee4b](https://github.com/vervelak/lastwar-alliance-manager/commit/82aee4b64ea2d9fb6a2829a6e43f07f00d76700f))
* bump Go directive to 1.26.11 for stdlib CVEs ([46470dc](https://github.com/vervelak/lastwar-alliance-manager/commit/46470dce68c36b7722b5b04f6da40d80c45c5059))
* dark-mode schedule contrast and chart re-theming ([9c21ac0](https://github.com/vervelak/lastwar-alliance-manager/commit/9c21ac0b722086a58a1fe46db9c717b72b2cede9))
* leadership NaN scores, dark-mode themes, mobile nav, UX fixes ([7b2d01f](https://github.com/vervelak/lastwar-alliance-manager/commit/7b2d01fa70dfdd00d923bf298f4fec6b9c7c6a52))
* Phase 2 UX polish — read-only banner, brand palette, modal focus trap ([105c001](https://github.com/vervelak/lastwar-alliance-manager/commit/105c001f4734bdc5b5a51e2c51832a60341d6b89))
* serve 404 via response interception instead of os.Stat ([7d4d7a6](https://github.com/vervelak/lastwar-alliance-manager/commit/7d4d7a68120a1371f75e2df2296e296428709529))
* set Go directive to 1.26.9 for stdlib CVEs + lint tool compat ([dce9a7a](https://github.com/vervelak/lastwar-alliance-manager/commit/dce9a7a4b6727ccd446b97e50e7e12f9a20eeba5))

## [1.0.2](https://github.com/vervelak/lastwar-alliance-manager/compare/v1.0.1...v1.0.2) (2026-09-10)


### Miscellaneous Chores

* **deps:** bump Go builder image to 1.27-alpine and align go.mod ([ac0aced](https://github.com/vervelak/lastwar-alliance-manager/commit/ac0aced3326328a7f701c0b4f9d4daf1f3f7d1cc))
* **deps:** bump modernc.org/sqlite 1.56.0 to 1.58.0 and golang.org/x/crypto 0.55.0 to 0.56.0 ([a0881e0](https://github.com/vervelak/lastwar-alliance-manager/commit/a0881e091f760218f84206ff02cc1fba3206878e), [d5fbe3c](https://github.com/vervelak/lastwar-alliance-manager/commit/d5fbe3c34f434737f2a5d9af998236c68cc7cf55))
* **deps:** bump docker GitHub Actions (build-push v7, setup-buildx v4, metadata v6, login v4) and download-artifact v8 ([8ac19a8](https://github.com/vervelak/lastwar-alliance-manager/commit/8ac19a8859c470acb87982516bd51aa9653b8ff7), [9111ed5](https://github.com/vervelak/lastwar-alliance-manager/commit/9111ed5b6a334c807b479d3ce86cd58eacd6dc06))
* **deps-dev:** bump @playwright/test 1.62.1 to 1.63.0 ([b24eabd](https://github.com/vervelak/lastwar-alliance-manager/commit/b24eabdff6e2b35be1d5d438dabd00f6654502cc))
* **ci:** align Go toolchain with Dockerfile, pin golangci-lint v2.13.2, group dependabot PRs, build Docker image once per run ([dc1710d](https://github.com/vervelak/lastwar-alliance-manager/commit/dc1710d280ae0e9c1856ef8e2a308e09bcd0558b))

## [1.0.1](https://github.com/vervelak/lastwar-alliance-manager/compare/v1.0.0...v1.0.1) (2026-08-25)


### Bug Fixes

* **ocr:** extract MG member rows via line-pair detection ([39cc217](https://github.com/vervelak/lastwar-alliance-manager/commit/39cc217f7214b640f752853aa666033268d8d7ae))
* **ocr:** extract MG member rows via line-pair detection ([#71](https://github.com/vervelak/lastwar-alliance-manager/issues/71)) ([6a339ff](https://github.com/vervelak/lastwar-alliance-manager/commit/6a339ff62a3e12cc1192da114ffd737c704c7229))
* **ocr:** extract MG MVP card name and damage via band detection ([a317f13](https://github.com/vervelak/lastwar-alliance-manager/commit/a317f137e18375f61fbc2b93758f9f09187203f0))
* **ocr:** extract MG MVP card name and damage via band detection ([b26886f](https://github.com/vervelak/lastwar-alliance-manager/commit/b26886f048d563c069599946fc3c10a45980cbfb))
* **ocr:** extract MG MVP name and damage via line detection ([#70](https://github.com/vervelak/lastwar-alliance-manager/issues/70)) ([55d5ae1](https://github.com/vervelak/lastwar-alliance-manager/commit/55d5ae1ddde75c98834bacf55ddde8653df8321a))
* **ocr:** parallelize MG/ZS import and add manual participant entry ([#69](https://github.com/vervelak/lastwar-alliance-manager/issues/69)) ([92fa51f](https://github.com/vervelak/lastwar-alliance-manager/commit/92fa51f817255b8936c9d771a719f4c529e7f66d))
* **ocr:** parse MG member names when closing bracket is misread ([9d9eeef](https://github.com/vervelak/lastwar-alliance-manager/commit/9d9eeef0cf94ce5f6b0d3ab74e6adef9b4f6088f))
* **ocr:** read donation points reliably via bilinear upscale + voting ([#67](https://github.com/vervelak/lastwar-alliance-manager/issues/67)) ([fbdd3b2](https://github.com/vervelak/lastwar-alliance-manager/commit/fbdd3b2534aac99386f8dc526d8d20159b75fe35))

## 1.0.0 (2026-08-21)


### ⚠ BREAKING CHANGES

* Removed /api/upload-screenshots and /api/confirm-member-updates endpoints

### Features

* Add alliance branding system and comprehensive UI/UX improvements ([dfcd861](https://github.com/vervelak/lastwar-alliance-manager/commit/dfcd861bc4ef2a4ab6e9125c974d66f997e897e0))
* Add backup assignment feature - backup can assign train to another member when conductor doesn't show ([a05e7a7](https://github.com/vervelak/lastwar-alliance-manager/commit/a05e7a728109e45f8ae8e0cb54b4e2a9d97ef2c1))
* add Desert Storm and Zombie Siege event tracking with OCR ([#58](https://github.com/vervelak/lastwar-alliance-manager/issues/58)) ([c086629](https://github.com/vervelak/lastwar-alliance-manager/commit/c086629605aa06772f5c01bda8794178ba50851c))
* add edge-detection helpers and row-based OCR for all 3 upload pipelines ([ce11ef0](https://github.com/vervelak/lastwar-alliance-manager/commit/ce11ef0bd5796736c526867d6c60e19e01f341da))
* add interactive charts and enhanced award details to rankings page ([eb67de5](https://github.com/vervelak/lastwar-alliance-manager/commit/eb67de5c075f6d0ea903320b753b900383c24b70))
* add Marshal Guard (Alliance Exercise) event tracking ([f2b9be2](https://github.com/vervelak/lastwar-alliance-manager/commit/f2b9be2f8167905e5fc6467a98265387fc396151))
* add member eligibility system for train scheduling ([9c4ee5e](https://github.com/vervelak/lastwar-alliance-manager/commit/9c4ee5e1f3de3fc3012c1dfccd9155b1606bd3d3))
* add member point accumulation timeline charts ([38c7f25](https://github.com/vervelak/lastwar-alliance-manager/commit/38c7f2526314e283fdd8ed8d63c99b784ad95956))
* Add modal dialogs for member add/edit with enhanced UI ([bbfe590](https://github.com/vervelak/lastwar-alliance-manager/commit/bbfe590c8613be95f58144f569fe8aeb06dc9e7c))
* add option to show inactive awards in member rankings ([b588046](https://github.com/vervelak/lastwar-alliance-manager/commit/b5880466387f564a4ec2439597bf4eb78c0e3461))
* Add screenshot upload system for automated member list updates ([43ca0ae](https://github.com/vervelak/lastwar-alliance-manager/commit/43ca0ae3fa40167c49b500fd00166a3653934f20))
* add Syneffo Ltd copyright footer with GitHub link ([d02eb4c](https://github.com/vervelak/lastwar-alliance-manager/commit/d02eb4cb38ad7506725812b009e0e4a8c32a6cf1))
* Add update script and improve awards page UX ([784f441](https://github.com/vervelak/lastwar-alliance-manager/commit/784f44175066efc8112ad43f31df05f8d3758e0c))
* add vertical lines on timeline charts showing conductor assignments ([e87a7e2](https://github.com/vervelak/lastwar-alliance-manager/commit/e87a7e28aa3492933b2ecf54dbfd25ff94e7300d))
* compact award display with week timing in rankings ([077711f](https://github.com/vervelak/lastwar-alliance-manager/commit/077711fbba13a595c7f099d141a377a5a57d458a))
* comprehensive improvements to recommendations page ([7ef80fb](https://github.com/vervelak/lastwar-alliance-manager/commit/7ef80fba02b6e4fd90899a1360b970f7f9000bd8))
* display nickname alongside actual name on all pages ([fde3558](https://github.com/vervelak/lastwar-alliance-manager/commit/fde355817c8f92861cf1f8391fd4af8412f35ab3))
* enhance CSV import with similarity detection and selective removal ([53c3d78](https://github.com/vervelak/lastwar-alliance-manager/commit/53c3d78a563eadee088360894127e2517c43f98d))
* implement stacking and expiration system for awards and recommendations ([8a09d0a](https://github.com/vervelak/lastwar-alliance-manager/commit/8a09d0aa9155edce2b29d5ce304818b93614e843))
* improve timeline charts with weekly aggregation and search ([547ffb6](https://github.com/vervelak/lastwar-alliance-manager/commit/547ffb6e252565e3aeba552ac24fd801c078ef4f))
* make VIP seat configurable via settings page ([11a50b3](https://github.com/vervelak/lastwar-alliance-manager/commit/11a50b358a096d120bcf1b252ffcf84ec263bb2a))
* member nicknames, OCR registry, VIP seat, backup rotation, win/save week modes ([bf3b633](https://github.com/vervelak/lastwar-alliance-manager/commit/bf3b633685159f7fc7ba964f01392c760ca88686))
* member profile analytics + leadership dashboard ([6fd857b](https://github.com/vervelak/lastwar-alliance-manager/commit/6fd857bb610485e2649d94cf4295a5feb700e3e9))
* move chart options and inactive awards toggle to individual member cards ([a249dc6](https://github.com/vervelak/lastwar-alliance-manager/commit/a249dc63b36b79b0c8d4e4266011f1400bb98a8f))
* recruitment tracker (issue [#11](https://github.com/vervelak/lastwar-alliance-manager/issues/11)) ([29b94f7](https://github.com/vervelak/lastwar-alliance-manager/commit/29b94f7e265a23c2b7983af5f3205908f543a2f0))
* tech donation tracking UI, settings, compliance, timeline (closes [#4](https://github.com/vervelak/lastwar-alliance-manager/issues/4)) ([#60](https://github.com/vervelak/lastwar-alliance-manager/issues/60)) ([9ae439b](https://github.com/vervelak/lastwar-alliance-manager/commit/9ae439b0409208c2ada8e06f6069c29e39301c59))
* Transform navigation to collapsible left sidebar ([ba68d0f](https://github.com/vervelak/lastwar-alliance-manager/commit/ba68d0ff33df69f1890215a82f666e38aa892d0e))


### Bug Fixes

* add database migration for eligible column ([cf1caf2](https://github.com/vervelak/lastwar-alliance-manager/commit/cf1caf2e378ae2878ef53e5daadd2e0c026ef8df))
* allow auto-scheduling with empty backup when no R4/R5 available ([d23a3c3](https://github.com/vervelak/lastwar-alliance-manager/commit/d23a3c3495f6fa9ad7c60e117129ed1981d814da))
* Allow negative numbers in dyno points on Android ([c9f24f9](https://github.com/vervelak/lastwar-alliance-manager/commit/c9f24f98787d959ac7b078603862b5b51958afb1))
* build all package files (go build .) not just main.go ([8c8a892](https://github.com/vervelak/lastwar-alliance-manager/commit/8c8a892c17ac43bb70118260cb57dad4d16f1bab))
* chart growth loops, panic recovery, timezone support, comprehensive UI tests ([25a7860](https://github.com/vervelak/lastwar-alliance-manager/commit/25a7860adf821e65d5e03a3d2b05c08093f3a343))
* Complete dark/light theme support across all pages ([6f5ec63](https://github.com/vervelak/lastwar-alliance-manager/commit/6f5ec630045c552fa002a75fa650dc1614d65747))
* Complete text color fixes for dark theme readability - part 2 ([c73e982](https://github.com/vervelak/lastwar-alliance-manager/commit/c73e982e65764c6cbe087b805ee32c9d5a767b7a))
* correct Nickname field placeholder text ([4d09bfe](https://github.com/vervelak/lastwar-alliance-manager/commit/4d09bfe2d8a1ecc807c9b406915fa09ea6d8684a))
* **db:** moved must_change_password migration for users table to before default admin creation ([#34](https://github.com/vervelak/lastwar-alliance-manager/issues/34)) ([e72a96f](https://github.com/vervelak/lastwar-alliance-manager/commit/e72a96f1dace61c35dea26fa682bec3b286062e4)), closes [#31](https://github.com/vervelak/lastwar-alliance-manager/issues/31)
* Ensure stat labels and values visible in rankings page light theme ([87dc4e8](https://github.com/vervelak/lastwar-alliance-manager/commit/87dc4e876e36ce83737c7c9153f1f6f60e4cab9f))
* Filter ineligible members from 'Next 3' train schedule calculation ([b10d1d5](https://github.com/vervelak/lastwar-alliance-manager/commit/b10d1d53c5ee3a8d879d1ec804d5aa0e29a5b4ce))
* Fix 2nd and 3rd place member card backgrounds in Rankings dark theme ([9278a76](https://github.com/vervelak/lastwar-alliance-manager/commit/9278a7634850c9a6e693f0be49761f49f97847c9))
* Fix add-award-section for dark theme support ([e3f7410](https://github.com/vervelak/lastwar-alliance-manager/commit/e3f74109fecde3edc8b5117ea2e40eccc271cb16))
* Fix Average Conductor Count text visibility in dark theme ([691b6e5](https://github.com/vervelak/lastwar-alliance-manager/commit/691b6e56b85e9fb814cdbb4a6809ca6cedb91401))
* Fix info-section white background in Rankings page dark theme ([7dc01f5](https://github.com/vervelak/lastwar-alliance-manager/commit/7dc01f597f5d9bce058d2da16e5ae53f38a58aa3))
* Fix nav-link hover background for dark theme ([3dd7e79](https://github.com/vervelak/lastwar-alliance-manager/commit/3dd7e7907db53ad63f2cdf0d97e7825623b9ba48))
* Fix power-upload-link background for dark theme ([8ee6228](https://github.com/vervelak/lastwar-alliance-manager/commit/8ee6228458bb8c7fdbea0541786b20fd73462709))
* Fix recommendation-meta text color for dark theme ([feb7679](https://github.com/vervelak/lastwar-alliance-manager/commit/feb76791ab88fc20d20cfd4bff0cb78fe7489f65))
* Fix screenshot-types and drop-zone backgrounds for dark theme ([2f347e6](https://github.com/vervelak/lastwar-alliance-manager/commit/2f347e69a3eba8877a02bd612b26781c2e223ed3))
* Fix storm building cards for dark theme support ([b5a0806](https://github.com/vervelak/lastwar-alliance-manager/commit/b5a080678ced681d13a1d8953f4107ce03ddb543))
* Fix upload section and preview items for dark theme support ([e139bf2](https://github.com/vervelak/lastwar-alliance-manager/commit/e139bf27b1a400e6d7231b06e61f31397536bb7a))
* guard getAllianceShortName against nil db ([#59](https://github.com/vervelak/lastwar-alliance-manager/issues/59)) ([5f19058](https://github.com/vervelak/lastwar-alliance-manager/commit/5f19058c1ee4a6daf1f8f72c1d71f1dbf345f3b7))
* handle NULL backup_id in train schedule API ([bab7f94](https://github.com/vervelak/lastwar-alliance-manager/commit/bab7f94fa0142535dfe00eb0d7d052bd4a513a8b))
* Improve chart container visibility in rankings page light theme ([7e979b9](https://github.com/vervelak/lastwar-alliance-manager/commit/7e979b907585bd335c308b16f31e08e7491650bb))
* Improve info-box readability in dark theme ([2f9c817](https://github.com/vervelak/lastwar-alliance-manager/commit/2f9c817d605247e549f6fa969c2da475e8029dfd))
* Improve visibility and text wrapping in recommendation stats cards ([099942a](https://github.com/vervelak/lastwar-alliance-manager/commit/099942ab1c7b46f254e1ed782db4ca6d26bcd6c3))
* Improve visibility of conductor statistics in ranking cards ([1e60d2a](https://github.com/vervelak/lastwar-alliance-manager/commit/1e60d2ae3c807c429d7854bdf179e5c310b8bdfc))
* improve VS ranking OCR - correct day tab detection and multi-line parser ([c314ad6](https://github.com/vervelak/lastwar-alliance-manager/commit/c314ad6e313916754c9091b86701bdfb251f28c7))
* **ocr:** harden member screenshot extraction against garbled readings ([#61](https://github.com/vervelak/lastwar-alliance-manager/issues/61)) ([00f8709](https://github.com/vervelak/lastwar-alliance-manager/commit/00f8709d568e1a36d53d2ee67f8731384134e842))
* **ocr:** harden VS and Power point extraction ([57e0057](https://github.com/vervelak/lastwar-alliance-manager/commit/57e0057536f00c427abbc73a953c579d0b613f3e))
* **ocr:** repair MG, VS, and Power extractor misreads ([0e22b0f](https://github.com/vervelak/lastwar-alliance-manager/commit/0e22b0f0d159c27cff4f136319a466d17461e65a))
* r4r5Middleware uses correct session cookie name (closes [#30](https://github.com/vervelak/lastwar-alliance-manager/issues/30)) ([#36](https://github.com/vervelak/lastwar-alliance-manager/issues/36)) ([31fb28e](https://github.com/vervelak/lastwar-alliance-manager/commit/31fb28eeb8044096584d1bbd89ce7ab48b95fa7a))
* Remove duplicate stat-card definition causing white-on-white text in light theme ([8238295](https://github.com/vervelak/lastwar-alliance-manager/commit/8238295beb4345519d0a9b8b01f66f473d09511d))
* Remove unused height variable in detectDayByColor ([6514aab](https://github.com/vervelak/lastwar-alliance-manager/commit/6514aab66f9edf13557f5dc0c57ef5abc6affa71))
* Replace all hardcoded #f8f9fa backgrounds with CSS variables for complete dark theme support ([1b5286c](https://github.com/vervelak/lastwar-alliance-manager/commit/1b5286cf3597629d74d8b0314c66981ef4c285af))
* Replace dark text colors with CSS variables for dark theme readability - part 1 ([d6a1e36](https://github.com/vervelak/lastwar-alliance-manager/commit/d6a1e3645db57ae44acb90d39a172a914c1a12e0))
* Replace hardcoded [#666](https://github.com/vervelak/lastwar-alliance-manager/issues/666) text color with CSS variable for dark theme readability ([db212df](https://github.com/vervelak/lastwar-alliance-manager/commit/db212df200c990d5ca080ea5b202b862d92e1b6d))
* rewrite MG OCR parser - extract names via [TAG] anchors, fuzzy bracket matching, merge by name across screenshots ([fa7e0ac](https://github.com/vervelak/lastwar-alliance-manager/commit/fa7e0ac5fafb0aaca336f5ed84162ceaaed0e635))
* show all stacked awards in rankings instead of previous week only ([4ea0c29](https://github.com/vervelak/lastwar-alliance-manager/commit/4ea0c29b506cb3fa69d2b906f46cd3ab12aad54b))
* Update info-text background for dark theme consistency ([425be58](https://github.com/vervelak/lastwar-alliance-manager/commit/425be587d52bbff16c842fc721a0389af2e89f0c))
* Update text colors in recommendation-notes and secondary-btn to use CSS variables ([1084e2a](https://github.com/vervelak/lastwar-alliance-manager/commit/1084e2af50260577bd7925859d005bb223d1e3e3))
* use requireAuth() across all pages; leadership score excludes conductor penalty ([7cacb31](https://github.com/vervelak/lastwar-alliance-manager/commit/7cacb316deac36327bafa2c2078b850bb9fe3af1))
