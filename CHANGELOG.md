# Changelog

## [2.0.0](https://github.com/whoiskevinrich/holodex/compare/v1.16.1...v2.0.0) (2027-01-02)


### ⚠ BREAKING CHANGES

* smart playlists, and Play all and Shuffle from any video grid
* **theming:** make Cinémathèque the only look

### 🚀 Features

* clear a studio from a video or a film ([4e2e782](https://github.com/whoiskevinrich/holodex/commit/4e2e782b0add3b3e110f5761f8ebbffb1a45938c))
* **curation:** let owners add an Overview when no source supplies one ([#402](https://github.com/whoiskevinrich/holodex/issues/402)) ([e375c17](https://github.com/whoiskevinrich/holodex/commit/e375c173a920353e22a82a8a59ae9e1948fa447d))
* **duplicates:** detect duplicates by shared provider external id ([6ecb3c5](https://github.com/whoiskevinrich/holodex/commit/6ecb3c5ed32fbb4bbeacf0a5e355de3637505fd2))
* **duplicates:** find duplicate video files, compare them side by side, keep the right one ([bf65fb5](https://github.com/whoiskevinrich/holodex/commit/bf65fb5f5200454fe7bf2c650d9da5f881e94aff))
* **duplicates:** find duplicate videos by matching file facts ([#608](https://github.com/whoiskevinrich/holodex/issues/608)) ([ee64db9](https://github.com/whoiskevinrich/holodex/commit/ee64db942b8006b87335e1da13430b1484a9bb99))
* **duplicates:** one lane per entity type and a compare panel for people and studios ([#565](https://github.com/whoiskevinrich/holodex/issues/565)) ([4d74ace](https://github.com/whoiskevinrich/holodex/commit/4d74ace38b837fd20bcbb34e39ec0db53029baf5))
* **duplicates:** provider-alias collisions leave the Duplicates queue ([#386](https://github.com/whoiskevinrich/holodex/issues/386)) ([0f53458](https://github.com/whoiskevinrich/holodex/commit/0f5345817103e45b0eb581726ac4083c06d7bfb9))
* **duplicates:** side-by-side evidence so a person pair is decidable ([5e0ce90](https://github.com/whoiskevinrich/holodex/commit/5e0ce904dafecd79c9e4777956400669068e7f0b)), refs [#382](https://github.com/whoiskevinrich/holodex/issues/382)
* **enrichment:** add a Search button to the enrich picker ([#647](https://github.com/whoiskevinrich/holodex/issues/647)) ([0249533](https://github.com/whoiskevinrich/holodex/commit/02495334240a58f660951c5ba0db82f739252a8d))
* **enrichment:** search a provider by ID or page link, and search on Enter ([#638](https://github.com/whoiskevinrich/holodex/issues/638)) ([1261171](https://github.com/whoiskevinrich/holodex/commit/12611719577091a4771b0db1eff7ef74c3bb70da))
* **enrichment:** search the person, studio and film pickers by ID or page link ([#640](https://github.com/whoiskevinrich/holodex/issues/640)) ([8eae8d0](https://github.com/whoiskevinrich/holodex/commit/8eae8d0f52f63de3a4a73df7c1be797dbe804aa7))
* **films:** delete a film from its detail page ([#491](https://github.com/whoiskevinrich/holodex/issues/491)) ([9702f2d](https://github.com/whoiskevinrich/holodex/commit/9702f2d5ee84feac13f528e552aca8df6a720585))
* **films:** list tiles and the film picker use the linked film's name ([46e1d7a](https://github.com/whoiskevinrich/holodex/commit/46e1d7a432741d2c1e8e52bc5a4115979dee14d6))
* **films:** say on the films list when the full film is available ([#656](https://github.com/whoiskevinrich/holodex/issues/656)) ([9e1ea62](https://github.com/whoiskevinrich/holodex/commit/9e1ea62c0b34dd16c8e9c6664412aa36f076a7d0))
* **films:** sort the films page by scenes, full film or release year ([#688](https://github.com/whoiskevinrich/holodex/issues/688)) ([6871059](https://github.com/whoiskevinrich/holodex/commit/687105947f782f0e0d9665e3913431b08035bd7a))
* **films:** the linked film decides a video's Film and Title by default ([ceac625](https://github.com/whoiskevinrich/holodex/commit/ceac625371816099421a7092f01cf692dcee43ec))
* keep line breaks in long-text fields ([#641](https://github.com/whoiskevinrich/holodex/issues/641)) ([1b2853b](https://github.com/whoiskevinrich/holodex/commit/1b2853b878acb9509b3c0796f712533ce0cde52a))
* **lists:** scroll the whole list on every library list ([#568](https://github.com/whoiskevinrich/holodex/issues/568)) ([544d6e8](https://github.com/whoiskevinrich/holodex/commit/544d6e81f4adb874f896d572a286070bbfe95e7a))
* **lists:** scroll the whole People and Studios list ([#567](https://github.com/whoiskevinrich/holodex/issues/567)) ([8c235da](https://github.com/whoiskevinrich/holodex/commit/8c235dac699ce098ea557d2682a5d8d0f978eb26))
* **media:** convert a video title to Title Case ([#609](https://github.com/whoiskevinrich/holodex/issues/609)) ([36a6a16](https://github.com/whoiskevinrich/holodex/commit/36a6a16408a325db10599f187f3707576b188bfc))
* **media:** flip a video horizontally from its details page ([#486](https://github.com/whoiskevinrich/holodex/issues/486)) ([04dd6ca](https://github.com/whoiskevinrich/holodex/commit/04dd6cadcc86d15a0031790ecf7e9f1612619090))
* **media:** pick the thumbnail frame by scrubbing the video ([#560](https://github.com/whoiskevinrich/holodex/issues/560)) ([68a3448](https://github.com/whoiskevinrich/holodex/commit/68a34481f3f813b659265c6b28c04461ce753663))
* **media:** rename media files from a template ([#575](https://github.com/whoiskevinrich/holodex/issues/575)) ([8de66af](https://github.com/whoiskevinrich/holodex/commit/8de66af51834b610a1d056e2bf233a2eaa5e2117))
* **media:** separate Date added from a new Updated sort pair ([#499](https://github.com/whoiskevinrich/holodex/issues/499)) ([992a24d](https://github.com/whoiskevinrich/holodex/commit/992a24de6743ffdd1094441b84bf1a6084025e6c))
* **media:** show, sort and filter by the decisions left on each video ([4d0d780](https://github.com/whoiskevinrich/holodex/commit/4d0d780e1c118c92be7f3dea48d76ea8c2e2ed48))
* **media:** step and pick a thumbnail frame with A, D and E ([#664](https://github.com/whoiskevinrich/holodex/issues/664)) ([b3aa58e](https://github.com/whoiskevinrich/holodex/commit/b3aa58e97cca2bb158ec03d99daf5439c0309b0f))
* **media:** trim a video's start or end, replacing it or saving an edition ([110f4ce](https://github.com/whoiskevinrich/holodex/commit/110f4ce7c5ff7a3f1360f9c5d017814959158b70))
* moving thumbnails — hover montage on grid cards ([#557](https://github.com/whoiskevinrich/holodex/issues/557)) ([6c9efcc](https://github.com/whoiskevinrich/holodex/commit/6c9efccdc81098d59abf3b6a5b8dd14d835bd9cb))
* **owner:** page the owner queues with Load more ([#540](https://github.com/whoiskevinrich/holodex/issues/540)) ([75a8362](https://github.com/whoiskevinrich/holodex/commit/75a83626f264c72ae4c0fe4da978d7921773dc79))
* **people:** add tags to a person ([#657](https://github.com/whoiskevinrich/holodex/issues/657)) ([63a4d69](https://github.com/whoiskevinrich/holodex/commit/63a4d69890801aac496e719609763a8685d1b03d))
* **people:** click a value to see everyone who shares it ([#682](https://github.com/whoiskevinrich/holodex/issues/682)) ([002af34](https://github.com/whoiskevinrich/holodex/commit/002af34533608882f75aa898a2d5bed0b94da467))
* **people:** collapse the person Details card by default ([#453](https://github.com/whoiskevinrich/holodex/issues/453)) ([23201ca](https://github.com/whoiskevinrich/holodex/commit/23201ca311a87f983e8406966f576ac37f675bf5))
* **people:** filter the People page with a tag query ([#663](https://github.com/whoiskevinrich/holodex/issues/663)) ([a1db11a](https://github.com/whoiskevinrich/holodex/commit/a1db11a51cc7a518d2c2f4d7e950c064a4e5428d))
* **people:** link similar people and show them on the person page ([#669](https://github.com/whoiskevinrich/holodex/issues/669)) ([0e819fd](https://github.com/whoiskevinrich/holodex/commit/0e819fdba9612c7ee493f77963de544d67eba355))
* **people:** refresh a person's old provider data on open ([#670](https://github.com/whoiskevinrich/holodex/issues/670)) ([d504b7d](https://github.com/whoiskevinrich/holodex/commit/d504b7d0e7f8276dec0f47f2ddf5d7124b16a70c))
* **playlists:** jump to any position in a run from the run strip ([#493](https://github.com/whoiskevinrich/holodex/issues/493)) ([94216e2](https://github.com/whoiskevinrich/holodex/commit/94216e21e17228d60457b6240374372687294627))
* **playlists:** smart playlist rules: dates, a cap, playlist references, resolved fields and watch history ([569395e](https://github.com/whoiskevinrich/holodex/commit/569395e5c297a8e8ca8a63c7da390ae546f72709))
* **query:** search by starts with and ends with using a star ([#652](https://github.com/whoiskevinrich/holodex/issues/652)) ([8a53e7d](https://github.com/whoiskevinrich/holodex/commit/8a53e7df67147fccfb2e295232d542f0b943fe7b))
* **rename:** let the owner edit the character table ([#588](https://github.com/whoiskevinrich/holodex/issues/588)) ([a778ec4](https://github.com/whoiskevinrich/holodex/commit/a778ec4cd8b79a0cb9ba15814b979cf66c97f821))
* **rename:** name tagged files that aren't in the library yet ([#660](https://github.com/whoiskevinrich/holodex/issues/660)) ([3a5d677](https://github.com/whoiskevinrich/holodex/commit/3a5d6771ad812a35cb73b8dfdf34193b96ec1c97))
* **rename:** name the linked film in a template with {film} ([#591](https://github.com/whoiskevinrich/holodex/issues/591)) ([e7bc389](https://github.com/whoiskevinrich/holodex/commit/e7bc38996a2112525490df56593185410e8344d1))
* **rename:** optional template tokens with {token?} ([#579](https://github.com/whoiskevinrich/holodex/issues/579)) ([72fcbf6](https://github.com/whoiskevinrich/holodex/commit/72fcbf665ff533b6146f75d59999b6acf0c49ed1))
* **rename:** rename out-of-date files on writeback ([#623](https://github.com/whoiskevinrich/holodex/issues/623)) ([53845a1](https://github.com/whoiskevinrich/holodex/commit/53845a10d2a4f6660565187f8360587d5825e3cf))
* **rename:** show the template match and the lock on one line on the video page ([#651](https://github.com/whoiskevinrich/holodex/issues/651)) ([84a15a9](https://github.com/whoiskevinrich/holodex/commit/84a15a94fc80b0015325c33020a31a46a56d122f))
* **scanner:** keep a video's identity when its file is moved or renamed ([#498](https://github.com/whoiskevinrich/holodex/issues/498)) ([f6d7298](https://github.com/whoiskevinrich/holodex/commit/f6d729810efb43ee25e06daef085fcfe84c280a5))
* **search:** AND, OR and NOT query language over browse ([#577](https://github.com/whoiskevinrich/holodex/issues/577)) ([7906048](https://github.com/whoiskevinrich/holodex/commit/7906048d3a2cf535becc82914710a8932be61c5a))
* **search:** filter and sort on provider links and field values ([#589](https://github.com/whoiskevinrich/holodex/issues/589)) ([a2cc306](https://github.com/whoiskevinrich/holodex/commit/a2cc306f043ef620e0f0d32196e0f6f0dd8fdf22))
* **search:** find videos by a person's tag ([#662](https://github.com/whoiskevinrich/holodex/issues/662)) ([eeb339a](https://github.com/whoiskevinrich/holodex/commit/eeb339a30d1222be44dd428fc4904735651e51bb))
* **search:** search promoted fields by name, on videos and inside person:( … ) ([#603](https://github.com/whoiskevinrich/holodex/issues/603)) ([9e9b84c](https://github.com/whoiskevinrich/holodex/commit/9e9b84c85dc0e11f8bf23ea353d6104b21497082))
* **search:** search videos by their people's fields with person:( … ) and show what can be searched ([7297c24](https://github.com/whoiskevinrich/holodex/commit/7297c24e8658ea12b7c4dd89863f216aa6d8bba5))
* smart playlists, and Play all and Shuffle from any video grid ([8ea55a0](https://github.com/whoiskevinrich/holodex/commit/8ea55a0edcee1ee11ed6609bac18234bb7317e87))
* **studios:** owner toggle for the studio image halo per role and palette ([#394](https://github.com/whoiskevinrich/holodex/issues/394)) ([38f0775](https://github.com/whoiskevinrich/holodex/commit/38f0775f1b0cc07e573b5eaf155a6ec9b2e50652))
* **studios:** studio hover card and one studio logo box everywhere ([#620](https://github.com/whoiskevinrich/holodex/issues/620)) ([bfbbf55](https://github.com/whoiskevinrich/holodex/commit/bfbbf5513e90865bab9802b87716a15a39244a17))
* **tags:** add tags to people from provider values ([#677](https://github.com/whoiskevinrich/holodex/issues/677)) ([ac4d46f](https://github.com/whoiskevinrich/holodex/commit/ac4d46fbda3a75cee077945a4f451df983cb8fed))
* **tags:** give multi-word tags a dashed alias automatically ([#485](https://github.com/whoiskevinrich/holodex/issues/485)) ([fdc368c](https://github.com/whoiskevinrich/holodex/commit/fdc368c57d9d8c22df2c2795798d0017d842b3fa))
* **tags:** let a person's tags count on their videos, always or as suggestions ([#684](https://github.com/whoiskevinrich/holodex/issues/684)) ([2617244](https://github.com/whoiskevinrich/holodex/commit/2617244623e309d7118c4ba87dc8937e3c0386a5))
* **tags:** let one provider value add several tags ([#680](https://github.com/whoiskevinrich/holodex/issues/680)) ([eaa2468](https://github.com/whoiskevinrich/holodex/commit/eaa24680fd877f80d5cf4e4ab8a034cd3bbe7e31))
* **tags:** manage tag aliases on the tag page and find tags by alias in search ([#428](https://github.com/whoiskevinrich/holodex/issues/428)) ([0052679](https://github.com/whoiskevinrich/holodex/commit/0052679f3962e6e7cf52e9f94eeeaab56462c223))
* **tags:** media page tag input stays open, suggests tags, sorts by status ([#443](https://github.com/whoiskevinrich/holodex/issues/443)) ([a6c8400](https://github.com/whoiskevinrich/holodex/commit/a6c8400ad1366ea9f48e1e863cc69d25d930a04c))
* **tags:** save chosen person tags to video files ([#665](https://github.com/whoiskevinrich/holodex/issues/665)) ([70b8720](https://github.com/whoiskevinrich/holodex/commit/70b87206a65a8cf63244e2962676b0dc7cc17d6b))
* **tags:** say why a tag shows 0, and delete a tag by hand ([#624](https://github.com/whoiskevinrich/holodex/issues/624)) ([d9a5462](https://github.com/whoiskevinrich/holodex/commit/d9a5462172da107cc767a534bf8b4d7039165160))
* **tags:** write tags to the file as a set, with on-file markers ([#398](https://github.com/whoiskevinrich/holodex/issues/398)) ([4e86e31](https://github.com/whoiskevinrich/holodex/commit/4e86e31f844b30623a0ae98dcc7c4cd03e3cef11))
* **theming:** make Cinémathèque the only look ([4fec2ba](https://github.com/whoiskevinrich/holodex/commit/4fec2babf9eb38ccd54cec12478700f73f5d4d47))
* **trash:** send videos missing for 30 days to Trash on their own ([#625](https://github.com/whoiskevinrich/holodex/issues/625)) ([c085acc](https://github.com/whoiskevinrich/holodex/commit/c085acc3d6239bfef2da0465112ea4f2581e1948))
* **web:** list views — shared Table view and Tags posters ([5e16c8d](https://github.com/whoiskevinrich/holodex/commit/5e16c8dfd757f6278ed506ae9774aeae59ebeb09))
* **web:** offer "+ Set edition" in the media header and as a text CTA on film rows ([#418](https://github.com/whoiskevinrich/holodex/issues/418)) ([5b54bb7](https://github.com/whoiskevinrich/holodex/commit/5b54bb7b1b5b51abfcef1f0446b715f5faf1806b))
* **web:** one sync verb, render-once fields and one source data disclosure on the media page ([70aa016](https://github.com/whoiskevinrich/holodex/commit/70aa01601bd24c79ebd9484edfb5082cdd96fa2e))
* **web:** page the People, Studios, Tags and Films lists ([#541](https://github.com/whoiskevinrich/holodex/issues/541)) ([577e3a4](https://github.com/whoiskevinrich/holodex/commit/577e3a42239c9dbabcce373c2d2228c91532a32e))
* **web:** remove the full-screen vignette and grain overlay ([#648](https://github.com/whoiskevinrich/holodex/issues/648)) ([d0940fc](https://github.com/whoiskevinrich/holodex/commit/d0940fc38ae2a9763f3fbd74a69713448a1e16c5))
* **web:** restore removed values and fold same-ish source choices ([#554](https://github.com/whoiskevinrich/holodex/issues/554)) ([4935339](https://github.com/whoiskevinrich/holodex/commit/493533918c39619ac0cae1583cbdb4a68dc40d07))
* **web:** say which provider an enrich came from, inline ([#520](https://github.com/whoiskevinrich/holodex/issues/520)) ([6bf3263](https://github.com/whoiskevinrich/holodex/commit/6bf3263c580a9a638ea60a1e581786339aca430f))
* **web:** share one sort, filter and view toolbar across list pages ([#403](https://github.com/whoiskevinrich/holodex/issues/403)) ([de97c86](https://github.com/whoiskevinrich/holodex/commit/de97c861efd8deb234cb4db3bc405c8aab6c8097))
* **web:** show chip-row provenance as provider icons ([#551](https://github.com/whoiskevinrich/holodex/issues/551)) ([b271ee1](https://github.com/whoiskevinrich/holodex/commit/b271ee11c578f4325aa9bb7b2d093d97dc8d22b8))
* **web:** show film Details to visitors, unboxed like studio ([#525](https://github.com/whoiskevinrich/holodex/issues/525)) ([fc27a35](https://github.com/whoiskevinrich/holodex/commit/fc27a352634af6f2bbd4a2c342a0cb569f5e3304))
* **web:** show the owner which core images are locked ([#516](https://github.com/whoiskevinrich/holodex/issues/516)) ([b614c44](https://github.com/whoiskevinrich/holodex/commit/b614c44c3c387f6f70aaf4922e61a8a69614a652))
* **web:** sort entity video grids, Random included ([#523](https://github.com/whoiskevinrich/holodex/issues/523)) ([a2cd000](https://github.com/whoiskevinrich/holodex/commit/a2cd0004b860eeb3df4f717015db8d0954c38b47))
* **web:** tell the owner when no metadata provider is configured ([#515](https://github.com/whoiskevinrich/holodex/issues/515)) ([d3e2450](https://github.com/whoiskevinrich/holodex/commit/d3e2450ebf13270bd1dfc78885c6066a73afc76d))
* **writeback:** choose the video poster in the writeback dialog ([#566](https://github.com/whoiskevinrich/holodex/issues/566)) ([e50cec1](https://github.com/whoiskevinrich/holodex/commit/e50cec1687e51ec7591f532d30dd6e080c308cf6))
* **writeback:** decide and select a field with one pick in the write dialog ([#671](https://github.com/whoiskevinrich/holodex/issues/671)) ([2cd991a](https://github.com/whoiskevinrich/holodex/commit/2cd991aec9ba3498dfde18136a4aa56f3468c3af))
* **writeback:** make the file's cover art the decided poster once it is written ([#672](https://github.com/whoiskevinrich/holodex/issues/672)) ([0d45dab](https://github.com/whoiskevinrich/holodex/commit/0d45dab35a35dd3b963cc3d22776d07ee9f95976))
* **writeback:** make the file's overview the decided one once a provider's is written ([#675](https://github.com/whoiskevinrich/holodex/issues/675)) ([1868512](https://github.com/whoiskevinrich/holodex/commit/1868512add207bda103fcf00e8f0ef6b1efb46a8))
* **writeback:** open missing fields already picked from the provider ([#666](https://github.com/whoiskevinrich/holodex/issues/666)) ([37e932b](https://github.com/whoiskevinrich/holodex/commit/37e932b5679af570a5d0a18297c0e3e30f3ca703))
* **writeback:** remux fragmented MP4 on write, restoring its tags ([ea57b67](https://github.com/whoiskevinrich/holodex/commit/ea57b67c5a9c0665f844d4c86e5fca1eb15ad58e))
* **writeback:** separate deciding from writing, and sort every media column both ways ([#650](https://github.com/whoiskevinrich/holodex/issues/650)) ([3c388ec](https://github.com/whoiskevinrich/holodex/commit/3c388ecab20ba266c2e661e3577ea484b0234e2f))
* **writeback:** witness fields writeback can't read back by the write ledger, and show the gap ([b72f35e](https://github.com/whoiskevinrich/holodex/commit/b72f35ea0960664222e7d69aef3c094c78a96e7f))
* **writeback:** write a video's collection to the file and remove it from the dialog ([#629](https://github.com/whoiskevinrich/holodex/issues/629)) ([208a3dc](https://github.com/whoiskevinrich/holodex/commit/208a3dc174fa08dc75f41f096469de911ddb3b32))


### 🐛 Bug Fixes

* **api:** keep replaced titles and filter values from visitors when data is out of date ([#690](https://github.com/whoiskevinrich/holodex/issues/690)) ([31ca089](https://github.com/whoiskevinrich/holodex/commit/31ca08912c173b26979206ad346fa13bd9d44dcb))
* **api:** keep replaced values from visitors when a page's reads fail ([#692](https://github.com/whoiskevinrich/holodex/issues/692)) ([0d006d7](https://github.com/whoiskevinrich/holodex/commit/0d006d798397084db8d55c3f5be018757b5da7ed))
* **api:** keep replaced values out of the filters when a read fails ([#694](https://github.com/whoiskevinrich/holodex/issues/694)) ([7d5c578](https://github.com/whoiskevinrich/holodex/commit/7d5c578ab967ce6b1763c507d413a15c496b5492))
* **api:** keep replaced values out of visitors' suggestions and person searches ([#691](https://github.com/whoiskevinrich/holodex/issues/691)) ([f390c07](https://github.com/whoiskevinrich/holodex/commit/f390c07ed872915a152854e02e98fd9f726a4a4f))
* **api:** owner-gate thumbnail regenerate ([#556](https://github.com/whoiskevinrich/holodex/issues/556)) ([4cf08a0](https://github.com/whoiskevinrich/holodex/commit/4cf08a0fe80b01e5228b8bb74b2a1cbfa5b3d62c))
* **api:** send visitors only the details a page shows ([#683](https://github.com/whoiskevinrich/holodex/issues/683)) ([3aebcec](https://github.com/whoiskevinrich/holodex/commit/3aebcecb5592e1b3bc0499b9711199a27b2564fa))
* **api:** withhold file size, raw tags and removed values from visitors ([#686](https://github.com/whoiskevinrich/holodex/issues/686)) ([cb83371](https://github.com/whoiskevinrich/holodex/commit/cb8337141bc331603084d7614ed6ddf72000006a))
* **auth:** keep unsaved edits when the auth proxy session expires ([#480](https://github.com/whoiskevinrich/holodex/issues/480)) ([3c71012](https://github.com/whoiskevinrich/holodex/commit/3c71012710ec95b4d1f7a19f64ae25c63cd1c8f7))
* **completeness:** score a video's film-derived Film and Title ([#436](https://github.com/whoiskevinrich/holodex/issues/436)) ([80c0eb9](https://github.com/whoiskevinrich/holodex/commit/80c0eb9cc20d415ec9192bca9364f8049865994b))
* **completeness:** stop a tag delete from stalling behind a whole-library re-score ([#627](https://github.com/whoiskevinrich/holodex/issues/627)) ([cc46587](https://github.com/whoiskevinrich/holodex/commit/cc4658759a84c2028d5bda8d5d6f6680e5f9cd3c))
* **completeness:** stop re-scoring every entity on the first page after a restart ([#401](https://github.com/whoiskevinrich/holodex/issues/401)) ([dbb4bfc](https://github.com/whoiskevinrich/holodex/commit/dbb4bfcd1ab7de12f8e69c95fdadc49e7a75ea0f))
* count every tag-sync job in the writeback progress dialog ([#555](https://github.com/whoiskevinrich/holodex/issues/555)) ([aa186ab](https://github.com/whoiskevinrich/holodex/commit/aa186abe008924d3db48ae81ec01c58383900890))
* **duplicates:** leave out video pairs already labeled as different parts or editions ([#607](https://github.com/whoiskevinrich/holodex/issues/607)) ([dab862a](https://github.com/whoiskevinrich/holodex/commit/dab862a0896d5108ae0dddf2236a48ba1bcbbe38))
* **enrichment:** find a typed ID again, and search only on Enter ([#646](https://github.com/whoiskevinrich/holodex/issues/646)) ([62408d3](https://github.com/whoiskevinrich/holodex/commit/62408d31c66f2a6aa0bab4b519e3672e266d6bd7))
* **enrichment:** let the Enrich picker search again past a dismissed provider ([#399](https://github.com/whoiskevinrich/holodex/issues/399)) ([8065d7d](https://github.com/whoiskevinrich/holodex/commit/8065d7d772a85ff8d46ba096d7dd498509d4d3de))
* **enrichment:** search a queue video's own title as words, never as an ID ([#644](https://github.com/whoiskevinrich/holodex/issues/644)) ([d8f3908](https://github.com/whoiskevinrich/holodex/commit/d8f3908d1db214c476ac4504fc4bda6546c4b094))
* **enrichment:** show only the exact record for a search by ID ([#643](https://github.com/whoiskevinrich/holodex/issues/643)) ([de29ab2](https://github.com/whoiskevinrich/holodex/commit/de29ab266fc90d3121c664adc0af06bdaf3ac61e))
* **extraction:** link a person or studio read from the file name ([#635](https://github.com/whoiskevinrich/holodex/issues/635)) ([8bc33b1](https://github.com/whoiskevinrich/holodex/commit/8bc33b114ae9df4fa64433c7369cbd84fdca50c1))
* let an attribute used as a source be picked and restored ([#676](https://github.com/whoiskevinrich/holodex/issues/676)) ([3dc697d](https://github.com/whoiskevinrich/holodex/commit/3dc697d71dead2a0cc827d9dcde49999479c22eb))
* **lists:** keep the scroll on Back under a completeness sort ([#570](https://github.com/whoiskevinrich/holodex/issues/570)) ([e90a78e](https://github.com/whoiskevinrich/holodex/commit/e90a78e26ca35fbc7231e46490924052735fd6f9))
* **maintenance:** keep older font types when flipping or trimming an MKV ([#673](https://github.com/whoiskevinrich/holodex/issues/673)) ([f72829b](https://github.com/whoiskevinrich/holodex/commit/f72829b123f24a1029933c0ef56d80b831f3167d))
* **maintenance:** keep the video's start time when flipping a file ([#674](https://github.com/whoiskevinrich/holodex/issues/674)) ([51b6674](https://github.com/whoiskevinrich/holodex/commit/51b6674625e1f978937457e0dc1d6c5a54278fbb))
* **media:** close the delete confirm when a run advances to the next item ([#445](https://github.com/whoiskevinrich/holodex/issues/445)) ([f47d87f](https://github.com/whoiskevinrich/holodex/commit/f47d87fb012d1fe91fd2956b1e748892fa116eab))
* **media:** drain before a missing-field read on /media/ids and smart playlists ([#612](https://github.com/whoiskevinrich/holodex/issues/612)) ([ee8ee78](https://github.com/whoiskevinrich/holodex/commit/ee8ee788ac981e11e9ee29df3ccd2d201a19b432))
* **media:** edit and remove a video's part and edition ([#628](https://github.com/whoiskevinrich/holodex/issues/628)) ([01df279](https://github.com/whoiskevinrich/holodex/commit/01df27992ee501aaef504ff60c6ddab221e2ecc6))
* **media:** keep every cover when flipping an MP4 that carries duplicates ([#501](https://github.com/whoiskevinrich/holodex/issues/501)) ([c12651e](https://github.com/whoiskevinrich/holodex/commit/c12651ef28c5f26ee275c523c4d40a8bd509dad1))
* **media:** let a flip pass verification on MP4s whose video names no encoder ([#500](https://github.com/whoiskevinrich/holodex/issues/500)) ([4d87ad8](https://github.com/whoiskevinrich/holodex/commit/4d87ad86695a5e3695102abbb7a489067ec02668))
* **media:** let a horizontal flip pass verification on real MP4 files ([#497](https://github.com/whoiskevinrich/holodex/issues/497)) ([43ffb13](https://github.com/whoiskevinrich/holodex/commit/43ffb13d1f5d29f059044cf8fb061a2d6c460d5a))
* **media:** show the whole title while renaming a long one ([#431](https://github.com/whoiskevinrich/holodex/issues/431)) ([9e9aeaf](https://github.com/whoiskevinrich/holodex/commit/9e9aeaffe64264f02a4d8e122442b496f55cbc1b))
* **media:** stop treating a film's other parts as duplicates ([#597](https://github.com/whoiskevinrich/holodex/issues/597)) ([150263b](https://github.com/whoiskevinrich/holodex/commit/150263b1ca483ad8e4f6e6d414490d4275cb2e90))
* **merge:** keep the merged person's or studio's enrichment and photos ([#569](https://github.com/whoiskevinrich/holodex/issues/569)) ([8a6d900](https://github.com/whoiskevinrich/holodex/commit/8a6d90083976769429937145751fafc4c6b5872b))
* **metadata:** filter by the values pages show, and show edited titles everywhere ([#687](https://github.com/whoiskevinrich/holodex/issues/687)) ([764d5ac](https://github.com/whoiskevinrich/holodex/commit/764d5ac6a69405b172e27259b3ad38f01196583d))
* **metadata:** pick Matroska tags by target level, not first occurrence ([#474](https://github.com/whoiskevinrich/holodex/issues/474)) ([7a59cde](https://github.com/whoiskevinrich/holodex/commit/7a59cde6c831e8656c459e4029803d036d76880d))
* never delete studios or tags carrying owner-authored data ([#463](https://github.com/whoiskevinrich/holodex/issues/463)) ([dd6ca94](https://github.com/whoiskevinrich/holodex/commit/dd6ca941d9f68fd4c2e093069e0676695138f935))
* only owner-made images keep an orphan person or studio ([#466](https://github.com/whoiskevinrich/holodex/issues/466)) ([a715b97](https://github.com/whoiskevinrich/holodex/commit/a715b975f91a965b29a1fe71b14d47f6859560dc))
* **people:** adding a removed person back reaches writeback and rename ([#633](https://github.com/whoiskevinrich/holodex/issues/633)) ([90b6b1e](https://github.com/whoiskevinrich/holodex/commit/90b6b1e3dd2c403e42425811f0a877a833a006c1))
* **people:** clearing or rematching a provider removes its images, aliases and link ([#571](https://github.com/whoiskevinrich/holodex/issues/571)) ([0df85b9](https://github.com/whoiskevinrich/holodex/commit/0df85b904db7672ba9156afc866ba7a6f8508442))
* **people:** fit the image crop editor to the viewport ([#649](https://github.com/whoiskevinrich/holodex/issues/649)) ([af35db2](https://github.com/whoiskevinrich/holodex/commit/af35db23ef524d3c09b39b0a69e84107cfa295ed))
* **people:** fold a linked person's alias into their name in the writeback row ([#481](https://github.com/whoiskevinrich/holodex/issues/481)) ([6f71540](https://github.com/whoiskevinrich/holodex/commit/6f715403244f915015b309bf98dd6422efe1f00d))
* **people:** keep a resting pointer from changing who Enter links ([#679](https://github.com/whoiskevinrich/holodex/issues/679)) ([b5e7eb7](https://github.com/whoiskevinrich/holodex/commit/b5e7eb78960841dcb2dfb1dc6c813e1c119cc67f))
* **people:** link a person or studio that arrives through an attached provider key ([#634](https://github.com/whoiskevinrich/holodex/issues/634)) ([1435653](https://github.com/whoiskevinrich/holodex/commit/143565364c508531b5a5573ff65ffb402749c005))
* **people:** merging people keeps each credit in its own file field ([#477](https://github.com/whoiskevinrich/holodex/issues/477)) ([3660bf5](https://github.com/whoiskevinrich/holodex/commit/3660bf58c70a806af043813989ab466f7448d94c))
* **people:** name a provider credit by its person id in writeback and rename ([#636](https://github.com/whoiskevinrich/holodex/issues/636)) ([7ef192d](https://github.com/whoiskevinrich/holodex/commit/7ef192d11e7566790ffbf6c12b28cd76a89bede6))
* **people:** removing a person covers credits that name them by provider id ([#637](https://github.com/whoiskevinrich/holodex/issues/637)) ([915b6ea](https://github.com/whoiskevinrich/holodex/commit/915b6ea5fdfc8a74e5cc848b7420fe7b31442a93))
* **people:** removing a person from a video covers every spelling of them ([#482](https://github.com/whoiskevinrich/holodex/issues/482)) ([14264cf](https://github.com/whoiskevinrich/holodex/commit/14264cf6f0b25d32121ae17c99f7d15b28023861))
* **people:** renaming a person rewrites their name on linked video files ([#473](https://github.com/whoiskevinrich/holodex/issues/473)) ([7157b9e](https://github.com/whoiskevinrich/holodex/commit/7157b9e7cc5cd3981464c5bfdad3735c6dcfc243))
* **people:** save a provider pick on a promoted field ([#689](https://github.com/whoiskevinrich/holodex/issues/689)) ([ede3e16](https://github.com/whoiskevinrich/holodex/commit/ede3e16907713beb01f45c6ca7b517046d539150))
* **people:** show people by their Displayed As name outside the person page ([e2ca6fe](https://github.com/whoiskevinrich/holodex/commit/e2ca6feb947d996b1d671114c6777d63cc657bcb))
* **rename:** blame the value that breaks read-back, not the first that differs ([#585](https://github.com/whoiskevinrich/holodex/issues/585)) ([400d3e6](https://github.com/whoiskevinrich/holodex/commit/400d3e604ca72133ed9a0e78671804921905fc47))
* **rename:** import files named from their tags without duplicates ([#661](https://github.com/whoiskevinrich/holodex/issues/661)) ([5449c42](https://github.com/whoiskevinrich/holodex/commit/5449c429037b0655f463b365725013bc99cea8df))
* **rename:** keep file names short enough to write back ([#621](https://github.com/whoiskevinrich/holodex/issues/621)) ([19a2ff3](https://github.com/whoiskevinrich/holodex/commit/19a2ff3eb12f7a92219d9c33e669fef296d274c0))
* **rename:** name each person once by canonical name in {people} ([#586](https://github.com/whoiskevinrich/holodex/issues/586)) ([9174b7f](https://github.com/whoiskevinrich/holodex/commit/9174b7f096473e69e9631094785ed22aa775ed4e))
* **rename:** name files with a film's canonical name ([#655](https://github.com/whoiskevinrich/holodex/issues/655)) ([78e8602](https://github.com/whoiskevinrich/holodex/commit/78e86029c7115f6d8bf19b08836e49d6a1a701f5))
* **rename:** name files with a studio's canonical name ([#654](https://github.com/whoiskevinrich/holodex/issues/654)) ([cdcdaf7](https://github.com/whoiskevinrich/holodex/commit/cdcdaf71f52921398a47fa0116045828727c268a))
* **rename:** never send null for a one-sided token change ([#592](https://github.com/whoiskevinrich/holodex/issues/592)) ([2dd8767](https://github.com/whoiskevinrich/holodex/commit/2dd8767292a9b9a5c315021ba21445f906d7f54e))
* **rename:** substitute readable stand-ins for illegal file-name characters ([#587](https://github.com/whoiskevinrich/holodex/issues/587)) ([efa55b9](https://github.com/whoiskevinrich/holodex/commit/efa55b9a1ccdc0a36ebfb57cf3ec73b929d93ba9))
* **rename:** update the video page's File name row after a metadata edit ([#606](https://github.com/whoiskevinrich/holodex/issues/606)) ([d1a49d0](https://github.com/whoiskevinrich/holodex/commit/d1a49d0840f4e7ad56d8f2f2feb79a7592655e7e))
* **scanner:** fill file tags for unchanged files indexed before migration 0054 ([#400](https://github.com/whoiskevinrich/holodex/issues/400)) ([ed88378](https://github.com/whoiskevinrich/holodex/commit/ed88378cdf909fb449ff5c1aa2a8da5b9033ba50))
* **scanner:** report a missing media path on rescan instead of "already running" ([#492](https://github.com/whoiskevinrich/holodex/issues/492)) ([37672b2](https://github.com/whoiskevinrich/holodex/commit/37672b277c6e9d26f3b0a21c7a667bf95ea395c3))
* **scanner:** surface failed files and an unreadable media root in Recent Failures ([#490](https://github.com/whoiskevinrich/holodex/issues/490)) ([fd893dd](https://github.com/whoiskevinrich/holodex/commit/fd893dd8b14a91b54a420a618fc8d3b2537dfcf8))
* **search:** find a studio by any of its aliases in global search ([#430](https://github.com/whoiskevinrich/holodex/issues/430)) ([1c60edb](https://github.com/whoiskevinrich/holodex/commit/1c60edb849a7a8e54acb59ffc9cb51060351bbc1))
* **search:** keep each page's search text to itself ([#678](https://github.com/whoiskevinrich/holodex/issues/678)) ([87ee070](https://github.com/whoiskevinrich/holodex/commit/87ee070a809b0db81e42b86f1f02cb5eea6dfdb1))
* **search:** keep every accepted query readable once stored ([#658](https://github.com/whoiskevinrich/holodex/issues/658)) ([78823fa](https://github.com/whoiskevinrich/holodex/commit/78823faad1a4aca6ed73709f92ba9cc8f38754a5))
* **search:** return a matched studio's and tag's videos in global search ([#433](https://github.com/whoiskevinrich/holodex/issues/433)) ([cebafd1](https://github.com/whoiskevinrich/holodex/commit/cebafd173443eee695aa9c713cf48e44b612dc6c))
* **studios:** drop the palette mode from the halo switch label ([9074238](https://github.com/whoiskevinrich/holodex/commit/90742382c1fd29a0c2ac7149a6dfc4d6f0fc870b))
* **studios:** renaming a studio rewrites its name on linked video files ([#476](https://github.com/whoiskevinrich/holodex/issues/476)) ([6698050](https://github.com/whoiskevinrich/holodex/commit/66980503cedf7ee5ee285601b6a0b5e233d4d430))
* **tags:** correct two texts about where a video's tags come from ([#685](https://github.com/whoiskevinrich/holodex/issues/685)) ([dc66c2f](https://github.com/whoiskevinrich/holodex/commit/dc66c2fe84f2b74ee3f1e0ab94c62465cfd22ab1))
* **tags:** keep a tag removed from a video out of its file writeback ([0e2fddf](https://github.com/whoiskevinrich/holodex/commit/0e2fddf2b132af1d4071fcb3e016de862b331604))
* **tags:** let removing a video's last tag be written back to the file ([#488](https://github.com/whoiskevinrich/holodex/issues/488)) ([fca90d3](https://github.com/whoiskevinrich/holodex/commit/fca90d3f1068860e5b5efc9025485dd7d137f383))
* **tags:** never add a blocked spelling as an automatic dashed alias ([#489](https://github.com/whoiskevinrich/holodex/issues/489)) ([23d3815](https://github.com/whoiskevinrich/holodex/commit/23d38159b17fe74ea4b8280d2e9e036c216362fe))
* **tags:** suggest a tag by its alias in the media add-tag input ([#574](https://github.com/whoiskevinrich/holodex/issues/574)) ([54c463d](https://github.com/whoiskevinrich/holodex/commit/54c463d1134d65ece9b659be955fc47b83a8dd79))
* **tags:** write an alias of an unattached tag as its canonical name ([#483](https://github.com/whoiskevinrich/holodex/issues/483)) ([4a1a921](https://github.com/whoiskevinrich/holodex/commit/4a1a921feedbb219a2501604dbf97e53d053dcfd))
* **trash:** permanently deleting a video removes its edits too ([#472](https://github.com/whoiskevinrich/holodex/issues/472)) ([2b93919](https://github.com/whoiskevinrich/holodex/commit/2b93919d2bba3c58935ffbfd45129c8a5c08803d))
* **trim:** carry cover images stored as video tracks instead of refusing the file ([#604](https://github.com/whoiskevinrich/holodex/issues/604)) ([3cb3174](https://github.com/whoiskevinrich/holodex/commit/3cb3174d22ea7e6e9649e93618d315c367481096))
* **web:** drop a trashed video from the grid it returns to ([#505](https://github.com/whoiskevinrich/holodex/issues/505)) ([2b6a1af](https://github.com/whoiskevinrich/holodex/commit/2b6a1afb9846fa7e807f3d20c70d93f9d6435cba))
* **web:** give chips a 24px tap target ([#549](https://github.com/whoiskevinrich/holodex/issues/549)) ([87a08a4](https://github.com/whoiskevinrich/holodex/commit/87a08a428bfe3ec714b83ec20d3321d5d792c699))
* **web:** give the unnumbered scene badge an opaque fill so it holds contrast ([#512](https://github.com/whoiskevinrich/holodex/issues/512)) ([6bc7676](https://github.com/whoiskevinrich/holodex/commit/6bc7676f12dea7a4557464fde346ea628927e6a2))
* **web:** keep a ?q= link's search on Media when the page is already open ([#504](https://github.com/whoiskevinrich/holodex/issues/504)) ([c3210b2](https://github.com/whoiskevinrich/holodex/commit/c3210b21d8678aa8d137261c6000a654af57c2b4))
* **web:** keep a list's scroll position across a full page reload ([8d8ce85](https://github.com/whoiskevinrich/holodex/commit/8d8ce859557be5864323f35cb7833b6c0cc10615))
* **web:** keep a resting pointer from changing which row Enter or Tab takes ([#681](https://github.com/whoiskevinrich/holodex/issues/681)) ([b7b4871](https://github.com/whoiskevinrich/holodex/commit/b7b48719bdb6856a90df139f029c8e26a20f9669))
* **web:** keep the crop frame at its role ratio in a short modal ([#531](https://github.com/whoiskevinrich/holodex/issues/531)) ([15453ee](https://github.com/whoiskevinrich/holodex/commit/15453ee980495aa3255e952fb804437218507a26))
* **web:** land entity pages on the hover card's #videos / #films anchors ([#509](https://github.com/whoiskevinrich/holodex/issues/509)) ([c465a70](https://github.com/whoiskevinrich/holodex/commit/c465a7066b873fbb5e2174e5e109b4c7ea1b2e82))
* **web:** let the scene-number fields clear to unnumbered ([#513](https://github.com/whoiskevinrich/holodex/issues/513)) ([920db9d](https://github.com/whoiskevinrich/holodex/commit/920db9d0c1102dbd77c84f7b0bfe73b1163551fa))
* **web:** make "+ Add overview" and "+ Set part" the page's text CTA ([#417](https://github.com/whoiskevinrich/holodex/issues/417)) ([11c7b7d](https://github.com/whoiskevinrich/holodex/commit/11c7b7dac2a38cccfc0021b4fd062b8aa3c89140))
* **web:** name the provider when the enrich picker can't reach it ([#514](https://github.com/whoiskevinrich/holodex/issues/514)) ([2c222c1](https://github.com/whoiskevinrich/holodex/commit/2c222c13a9b69ab22e022a4370081a898d5e7504))
* **web:** refresh a restored list after any write, not per mutation ([#507](https://github.com/whoiskevinrich/holodex/issues/507)) ([81b6edd](https://github.com/whoiskevinrich/holodex/commit/81b6edd10c2f9aeac02d7ce0047c173ba3a14f59))
* **web:** restore a list's place only on Back or reload, not on a link ([#510](https://github.com/whoiskevinrich/holodex/issues/510)) ([09f6200](https://github.com/whoiskevinrich/holodex/commit/09f6200ba173b0344b32d2349c56628abae713b6))
* **web:** share one Details section between the film and studio pages ([#529](https://github.com/whoiskevinrich/holodex/issues/529)) ([b354a73](https://github.com/whoiskevinrich/holodex/commit/b354a738cb3ab8b4bbc69f74d1f014c777765ba5))
* **web:** show a restored item when returning to the Media grid ([#506](https://github.com/whoiskevinrich/holodex/issues/506)) ([6d34597](https://github.com/whoiskevinrich/holodex/commit/6d345973eebe1b0b1ae26be2e909dc09b240d105))
* **web:** stack writeback candidates on measured chip width ([#532](https://github.com/whoiskevinrich/holodex/issues/532)) ([98b4ceb](https://github.com/whoiskevinrich/holodex/commit/98b4ceb13dd6394881beb9ddeaf3a6a05faf02eb))
* **web:** stack writeback chips that would clip in a narrow column ([#533](https://github.com/whoiskevinrich/holodex/issues/533)) ([4ed1fce](https://github.com/whoiskevinrich/holodex/commit/4ed1fce66bb317edb5306b310fec02f500de54b6))
* **web:** wrap long category names, and add film/category text rungs to the geometry harness ([#545](https://github.com/whoiskevinrich/holodex/issues/545)) ([3983544](https://github.com/whoiskevinrich/holodex/commit/39835446f2414ec151836c502b2f10a811cad681))
* **writeback:** bound a char-ref code point before converting it to a rune ([#457](https://github.com/whoiskevinrich/holodex/issues/457)) ([03de784](https://github.com/whoiskevinrich/holodex/commit/03de7840ef73b41085d2a675b9eadaa5692c9aa8))
* **writeback:** drop character references to XML-illegal code points in MKV tags ([#438](https://github.com/whoiskevinrich/holodex/issues/438)) ([2fc2f2a](https://github.com/whoiskevinrich/holodex/commit/2fc2f2a5d938a9ddf102f0d9e0334d9aa736a8c4))
* **writeback:** make a genres writeback match every tag key on the file to the UI ([#397](https://github.com/whoiskevinrich/holodex/issues/397)) ([99f6195](https://github.com/whoiskevinrich/holodex/commit/99f61954b52e06b965092ef1041686801a07cceb))
* **writeback:** name the file tag of a field kept empty ([#667](https://github.com/whoiskevinrich/holodex/issues/667)) ([f42928a](https://github.com/whoiskevinrich/holodex/commit/f42928a9779477c9f6ba9f7487fb20fcfb0ed501))
* **writeback:** never reuse a finished job's id, so each write takes its own snapshot ([#429](https://github.com/whoiskevinrich/holodex/issues/429)) ([0607557](https://github.com/whoiskevinrich/holodex/commit/060755768e0ec3106cb344d0320f10f225ed200f))
* **writeback:** read back an MKV cover that mkvpropedit moved past the video data ([#426](https://github.com/whoiskevinrich/holodex/issues/426)) ([505753b](https://github.com/whoiskevinrich/holodex/commit/505753ba5b65d8ccd91267147da712da101bbe7e))
* **writeback:** read MKV tags correctly when they or the path are non-ASCII ([#442](https://github.com/whoiskevinrich/holodex/issues/442)) ([9fc0f2d](https://github.com/whoiskevinrich/holodex/commit/9fc0f2dfebb32264ac5b0382c48836864cf9cefe))
* **writeback:** read MKV tags past the first Cluster before filtering or snapshotting them ([#427](https://github.com/whoiskevinrich/holodex/issues/427)) ([910224a](https://github.com/whoiskevinrich/holodex/commit/910224aed5e2e574585ad726b30dfce4fbec97c8))
* **writeback:** refuse fragmented MP4 with a remux hint instead of a raw exiftool error ([0634d6f](https://github.com/whoiskevinrich/holodex/commit/0634d6ff6027f6ca9bf1986b2ec6ee0cb8337276))
* **writeback:** replace a cover of any format on the mkvpropedit path too ([af2157b](https://github.com/whoiskevinrich/holodex/commit/af2157bb098c3919e986ab39d517d1f199fcbcc1))
* **writeback:** replace an MKV cover of any format without breaking the remux ([f0c2847](https://github.com/whoiskevinrich/holodex/commit/f0c2847774a6ea885bb83a1e3c88d67a211c4a20))
* **writeback:** strip XML-illegal characters from MKV tag documents ([#425](https://github.com/whoiskevinrich/holodex/issues/425)) ([c0be0e6](https://github.com/whoiskevinrich/holodex/commit/c0be0e64807ccd18655eef188ea848683ab808fd))
* **writeback:** write an MP4's original language where it reads back, and read the tagline back ([#502](https://github.com/whoiskevinrich/holodex/issues/502)) ([aa1949b](https://github.com/whoiskevinrich/holodex/commit/aa1949b310dabe44b5d34a3326b174eadb6a7b81))
* **writeback:** write films and studios by their canonical name ([#653](https://github.com/whoiskevinrich/holodex/issues/653)) ([3f9347f](https://github.com/whoiskevinrich/holodex/commit/3f9347f71255d9e23b1a5afa89f24d681fc2fb20))
* **writeback:** write MKV tags beside per-track tags instead of silently dropping them ([175035d](https://github.com/whoiskevinrich/holodex/commit/175035d812169ff53961eb21b27137ddccd16b47))
* **writeback:** write multi-value genres as one comma-delimited string ([#396](https://github.com/whoiskevinrich/holodex/issues/396)) ([4968630](https://github.com/whoiskevinrich/holodex/commit/4968630be1bb0f83f910042f80059e7f188b7718))
* **writeback:** write the automatic poster when it is picked or the only image ([#693](https://github.com/whoiskevinrich/holodex/issues/693)) ([6595ba8](https://github.com/whoiskevinrich/holodex/commit/6595ba840536feb5334aad7a8ec390187e720e0b))
* **writeback:** write the cast from the dialog like tags ([#617](https://github.com/whoiskevinrich/holodex/issues/617)) ([8545439](https://github.com/whoiskevinrich/holodex/commit/8545439e6b90fdd9aeca6eb87830d066edb655eb))


### ⚡ Performance

* **people:** serve person images at the width each surface needs ([#543](https://github.com/whoiskevinrich/holodex/issues/543)) ([3ef196a](https://github.com/whoiskevinrich/holodex/commit/3ef196a990ed1cb4779a86275f88be5ebfd84cb8))
* **web:** lighten the Tags pages and share Load more across every paged list ([#542](https://github.com/whoiskevinrich/holodex/issues/542)) ([2ca7dbd](https://github.com/whoiskevinrich/holodex/commit/2ca7dbde24f05c104270e0ee6d30d734c4329022))
* **web:** search pickers on the server instead of loading whole tables ([#539](https://github.com/whoiskevinrich/holodex/issues/539)) ([3d95f52](https://github.com/whoiskevinrich/holodex/commit/3d95f5262511bd24692e4eda096d9568a03e172c))


### 🚜 Refactor

* **config:** remove unused cache_max_memory_mb and redis_url settings ([#479](https://github.com/whoiskevinrich/holodex/issues/479)) ([392fa46](https://github.com/whoiskevinrich/holodex/commit/392fa468e1daa7bf7bd5e9d5f2fc57d1b9564f73))
* **web:** consolidate hand-rolled modals into one shared Modal primitive ([#519](https://github.com/whoiskevinrich/holodex/issues/519)) ([7ba0fcc](https://github.com/whoiskevinrich/holodex/commit/7ba0fcc1779257f8589c7ca14c4c796e2b2a3c8e))
* **web:** delete filterPreference and purge legacy filter keys ([#530](https://github.com/whoiskevinrich/holodex/issues/530)) ([9835a1f](https://github.com/whoiskevinrich/holodex/commit/9835a1f176fe555d163db61958eb95926b7c8f62))
* **web:** drop the client leftovers of the retired missing-facet filter ([#503](https://github.com/whoiskevinrich/holodex/issues/503)) ([ea348ae](https://github.com/whoiskevinrich/holodex/commit/ea348aecd5593ce1edea9bbf91f5b5e58c1ce5d3))
* **web:** import from #lib subpath imports instead of the $lib alias ([#496](https://github.com/whoiskevinrich/holodex/issues/496)) ([d663b07](https://github.com/whoiskevinrich/holodex/commit/d663b079beb9ad9622a596287176c79b0ff9b077))
* **web:** rename the adminMode store to ownerView ([#534](https://github.com/whoiskevinrich/holodex/issues/534)) ([8752f06](https://github.com/whoiskevinrich/holodex/commit/8752f067730cc7dd3c59d939c27f163ea061b442))


### 📚 Documentation

* **architecture:** cite the squash commit for list-snapshot freshness ([#508](https://github.com/whoiskevinrich/holodex/issues/508)) ([86767b4](https://github.com/whoiskevinrich/holodex/commit/86767b4a2f45ff8078e14b9c41de79a40b48cc1c))
* **architecture:** fold foundation ADRs into four topic docs ([#446](https://github.com/whoiskevinrich/holodex/issues/446)) ([64e1c11](https://github.com/whoiskevinrich/holodex/commit/64e1c11e6e22ada6b85568c1d26055aafe0487d1))
* **architecture:** fold relationship, image and ingest ADRs into topic docs ([#449](https://github.com/whoiskevinrich/holodex/issues/449)) ([ea5978c](https://github.com/whoiskevinrich/holodex/commit/ea5978c47c88fbd244a6e062d3d473e47f11b9be))
* **architecture:** fold resolver, provider and identity ADRs into topic docs ([#447](https://github.com/whoiskevinrich/holodex/issues/447)) ([d3e1078](https://github.com/whoiskevinrich/holodex/commit/d3e107822d7ff8c5da02fafd450ac67838f478c0))
* **architecture:** fold writeback, jobs and browse ADRs into topic docs ([#450](https://github.com/whoiskevinrich/holodex/issues/450)) ([b92c91e](https://github.com/whoiskevinrich/holodex/commit/b92c91effa6b72637900ec69005b5c4b5da9894d))
* **architecture:** link file-maintenance decisions to their squash commit ([#495](https://github.com/whoiskevinrich/holodex/issues/495)) ([56c62fd](https://github.com/whoiskevinrich/holodex/commit/56c62fd39d55a583c822ba6b6dd5ba45a458535b))
* **architecture:** link the hotfix-lane decision to its squash commit ([9a3d806](https://github.com/whoiskevinrich/holodex/commit/9a3d8067c97a6d433038a4416edb5eb7fbadae18))
* **architecture:** pin F87 decisions to their squash commit ([#578](https://github.com/whoiskevinrich/holodex/issues/578)) ([abd17f7](https://github.com/whoiskevinrich/holodex/commit/abd17f7a52bad13077eaae4cd0e8b11c5bef91b1))
* **architecture:** pin F90's decisions to its squash commit ([#611](https://github.com/whoiskevinrich/holodex/issues/611)) ([d49abd9](https://github.com/whoiskevinrich/holodex/commit/d49abd9be8de3110bd22be33d539e26e888a2b48))
* **architecture:** pin media-ingest decisions to their squash commits ([#626](https://github.com/whoiskevinrich/holodex/issues/626)) ([02f8815](https://github.com/whoiskevinrich/holodex/commit/02f8815fbf951da93adb82efb163e33128906e8a))
* **architecture:** pin the cast set row's decision to its squash commit ([#619](https://github.com/whoiskevinrich/holodex/issues/619)) ([cefbca7](https://github.com/whoiskevinrich/holodex/commit/cefbca7b4512f2047bdbbfb01a468d2422c96b4c))
* **architecture:** pin the component-composition decision to its squash ([#522](https://github.com/whoiskevinrich/holodex/issues/522)) ([53cb2d6](https://github.com/whoiskevinrich/holodex/commit/53cb2d62df96122893e08976468397b421e1a19a))
* **architecture:** pin the component-test harness decision to its squash ([#518](https://github.com/whoiskevinrich/holodex/issues/518)) ([e6d4cc9](https://github.com/whoiskevinrich/holodex/commit/e6d4cc9b09d9034799faefca09c32d78197196be))
* **architecture:** pin the hover-montage decision to its squash commit ([#558](https://github.com/whoiskevinrich/holodex/issues/558)) ([c6f7dd4](https://github.com/whoiskevinrich/holodex/commit/c6f7dd4631dae5bf7cff3909ef21578c8a0ecf60))
* **architecture:** pin the person index decision to its squash commit ([#602](https://github.com/whoiskevinrich/holodex/issues/602)) ([6744e8a](https://github.com/whoiskevinrich/holodex/commit/6744e8ab48b435bd1abc062ef180402905caa84d))
* **architecture:** pin the person tags decision to its squash commit ([#659](https://github.com/whoiskevinrich/holodex/issues/659)) ([9faee4f](https://github.com/whoiskevinrich/holodex/commit/9faee4fc4f6a8e04b8862bc0b8ea1c2ef4fb7548))
* **architecture:** pin the still-track trim decision to its squash commit ([#605](https://github.com/whoiskevinrich/holodex/issues/605)) ([e5f41db](https://github.com/whoiskevinrich/holodex/commit/e5f41dbeffdf28071b747c7ccf689f4789352449))
* **architecture:** pin the undecided flag's decision to its squash commit ([a487c2c](https://github.com/whoiskevinrich/holodex/commit/a487c2cc5a31e9329ec0d8887772d6e7ce714eef))
* **architecture:** pin the unit-separator decision to its squash commit ([#642](https://github.com/whoiskevinrich/holodex/issues/642)) ([3ebff3f](https://github.com/whoiskevinrich/holodex/commit/3ebff3fded2e2d17bd3c19bbfad0e0eada4964bb))
* **architecture:** record the frontend component-composition decision in stack.md ([#521](https://github.com/whoiskevinrich/holodex/issues/521)) ([5e1da30](https://github.com/whoiskevinrich/holodex/commit/5e1da30c616d790a8e0a2d7bb6224eee4d02fd9c))
* **ci:** describe the enforced merge gate and the gate check's real name ([b643959](https://github.com/whoiskevinrich/holodex/commit/b6439593c97fd160dc11fa0e531e8ca4ce928e1d))
* **ci:** record the release-tags ruleset next to the merge gate ([cfd743d](https://github.com/whoiskevinrich/holodex/commit/cfd743d5350fadbf657eda0dfc5a1034b8f9e89b))
* **films:** record search and title sort reading the file title as deliberate ([#437](https://github.com/whoiskevinrich/holodex/issues/437)) ([f83a593](https://github.com/whoiskevinrich/holodex/commit/f83a593387d922d4c1e5f24792597d92650d2ff9))
* **people:** drop the hover card's alias-overflow follow-up ([#389](https://github.com/whoiskevinrich/holodex/issues/389)) ([1b817ea](https://github.com/whoiskevinrich/holodex/commit/1b817eaf4ff17986c1b8dfd2ca2274cdc5e311f7))
* **spec:** drop the bulk title pass from F92 ([#610](https://github.com/whoiskevinrich/holodex/issues/610)) ([acc3c1b](https://github.com/whoiskevinrich/holodex/commit/acc3c1be7ad2325166a81a394b832cce0bd9de90))
* **spec:** give the People poster view F93 and point F90 at F55's filter ([#613](https://github.com/whoiskevinrich/holodex/issues/613)) ([a09ee1b](https://github.com/whoiskevinrich/holodex/commit/a09ee1b1d0942a23cf40094986d286c0a420824f))
* **spec:** retitle F55 as the metadata-gaps spec ([#615](https://github.com/whoiskevinrich/holodex/issues/615)) ([16b31a0](https://github.com/whoiskevinrich/holodex/commit/16b31a0aa35898c502aac93933e88ad7bd5bb983))
* **specs:** carry foundation ADR rules into their specs and operator docs ([#452](https://github.com/whoiskevinrich/holodex/issues/452)) ([0e9a57a](https://github.com/whoiskevinrich/holodex/commit/0e9a57a7c35bb44ea2a02b4db4a1c70d109ad822))
* **specs:** carry the remaining ADR product and UI rules into specs and designs ([#454](https://github.com/whoiskevinrich/holodex/issues/454)) ([c8106d9](https://github.com/whoiskevinrich/holodex/commit/c8106d91a276c39f1225ec8fda76920bfb04e06d))
* **specs:** correct film enrichment of title, aliases and unknown keys ([#524](https://github.com/whoiskevinrich/holodex/issues/524)) ([6694460](https://github.com/whoiskevinrich/holodex/commit/6694460bc945255e35c86f1f16c14748345805df))
* **web:** correct outdated comments in three entity components ([#698](https://github.com/whoiskevinrich/holodex/issues/698)) ([cc5fc34](https://github.com/whoiskevinrich/holodex/commit/cc5fc346fb55f420b31b2b1de8846229b5dc8062))


### 🧪 Testing

* **geometry:** person hover card clamp and no-scroll rungs ([#390](https://github.com/whoiskevinrich/holodex/issues/390)) ([ecc5207](https://github.com/whoiskevinrich/holodex/commit/ecc5207c4129a0009c4b4eb67a3f09d2f7ab10fe))
* **geometry:** studio hover card rungs on the Studios list ([#622](https://github.com/whoiskevinrich/holodex/issues/622)) ([f784631](https://github.com/whoiskevinrich/holodex/commit/f7846318f3a513216a353577b6ff4ae1e337daca))
* **metadata:** keep the Matroska target-level test meaningful under exiftool 13.25 ([#494](https://github.com/whoiskevinrich/holodex/issues/494)) ([7bb48f3](https://github.com/whoiskevinrich/holodex/commit/7bb48f325ddede127eb0216051967ecd418c1f82))
* **web:** add a Playwright navigation harness for list-page state ([#409](https://github.com/whoiskevinrich/holodex/issues/409)) ([4003b25](https://github.com/whoiskevinrich/holodex/commit/4003b259e708fe82da248576568a0b2f69b197da))
* **web:** add a Vitest browser-mode component-test harness ([#517](https://github.com/whoiskevinrich/holodex/issues/517)) ([d3b92f4](https://github.com/whoiskevinrich/holodex/commit/d3b92f4c41c668b1b836f5147a1e1e0bc8238d05))
* **web:** repoint two harness checks gone stale with F80 paging ([2c8d5dc](https://github.com/whoiskevinrich/holodex/commit/2c8d5dc3a321e48758829179758dcf80249f9990))
* **web:** wait for the grid's refetch before checking a trashed card is gone ([#511](https://github.com/whoiskevinrich/holodex/issues/511)) ([c8fda7e](https://github.com/whoiskevinrich/holodex/commit/c8fda7e4274e81c59bb4d710fd4507d394c22c4f))


### ⚙️ CI / Build

* bundle MKVToolNix on a trixie runtime so MKV writeback edits in place ([c7d7bd1](https://github.com/whoiskevinrich/holodex/commit/c7d7bd1e9b729854bb77e75342adb4047a61c8c3))
* **frontend:** install only the headless shell, cached, without apt deps ([#562](https://github.com/whoiskevinrich/holodex/issues/562)) ([9a08ff7](https://github.com/whoiskevinrich/holodex/commit/9a08ff7bb7732496f25a0a45ad2b941b43aea56f))
* **image:** cross-compile build stages and give each workflow its own cache scope ([#448](https://github.com/whoiskevinrich/holodex/issues/448)) ([e59110f](https://github.com/whoiskevinrich/holodex/commit/e59110f43ce3cb6a2db518104ec52165cca15893))
* **jira:** let a docs-only merge fire Done when the worklog posture has no design gate ([#471](https://github.com/whoiskevinrich/holodex/issues/471)) ([c1a5aeb](https://github.com/whoiskevinrich/holodex/commit/c1a5aeb262f888a91fcfa5f657828e49a0192297))
* **release:** add a hotfix lane that promotes from release/vX.Y branches ([7e2389d](https://github.com/whoiskevinrich/holodex/commit/7e2389d3e06a6ae3deb47a4f20abba43fc43abda))
* **scan:** limit Trivy SARIF uploads to the CRITICAL,HIGH threshold ([17782ba](https://github.com/whoiskevinrich/holodex/commit/17782baeb1e788def9b00c9f847b2c80c89e13c3))

## [1.16.1](https://github.com/whoiskevinrich/holodex/compare/v1.16.0...v1.16.1) (2026-09-23)


### ⚙️ CI / Build

* **provider-tmdb:** run the sidecar on a distroless base and probe health from the binary ([#379](https://github.com/whoiskevinrich/holodex/issues/379)) ([4178681](https://github.com/whoiskevinrich/holodex/commit/4178681fc7d8a4e5702df36fd7ca67d63adc0bf2))

## [1.16.0](https://github.com/whoiskevinrich/holodex/compare/v1.15.0...v1.16.0) (2026-09-22)


### 🚀 Features

* **browse:** remember each index page's filters across visits (SP5) ([#378](https://github.com/whoiskevinrich/holodex/issues/378)) ([4609a16](https://github.com/whoiskevinrich/holodex/commit/4609a165abfe1e18852fa7eac80b3f1137e16a40))
* **completeness:** required-band score, extras overfill, ring badge on cards (F65) ([#350](https://github.com/whoiskevinrich/holodex/issues/350)) ([e7e765e](https://github.com/whoiskevinrich/holodex/commit/e7e765eca51e745a556eb4842247c26b1bea8de6))
* **completeness:** ring badge is a button — click refreshes the one entity like the sweep (F65.8) ([#373](https://github.com/whoiskevinrich/holodex/issues/373)) ([7f8c067](https://github.com/whoiskevinrich/holodex/commit/7f8c067879efaee81cdc505c7f3d8ad2ed00216f))
* **curation:** two-tier field editing model (HOLODEX-268) ([#234](https://github.com/whoiskevinrich/holodex/issues/234)) ([ae9ecf7](https://github.com/whoiskevinrich/holodex/commit/ae9ecf7779457833e7cb550328f8393aa8f49c6e))
* **enrich:** candidate thumbnail box follows the entity kind — media backdrop, studio logo ([#352](https://github.com/whoiskevinrich/holodex/issues/352)) ([66280fc](https://github.com/whoiskevinrich/holodex/commit/66280fc406b4c579032a59c18f044e7f5a84eda4))
* **enrich:** candidate thumbnail in the resolve picker (F64) ([#346](https://github.com/whoiskevinrich/holodex/issues/346)) ([faccc69](https://github.com/whoiskevinrich/holodex/commit/faccc69461f79535548c7eefdb7147ccfe3975ad))
* **enrichment:** entity refresh sweep (F66) — ADR-103 + implementation ([#367](https://github.com/whoiskevinrich/holodex/issues/367)) ([a9815b1](https://github.com/whoiskevinrich/holodex/commit/a9815b1dda5158ef6038ce2c8f078e4330eac816))
* **enrichment:** entity refresh sweep (F66) — refresh all people / studios from System Activity ([#360](https://github.com/whoiskevinrich/holodex/issues/360)) ([6fe1cf9](https://github.com/whoiskevinrich/holodex/commit/6fe1cf96957560831c6160c10a16f4deea2db791))
* **enrichment:** media header pill derives from the provider match, not only the file tag ([#363](https://github.com/whoiskevinrich/holodex/issues/363)) ([726b1a7](https://github.com/whoiskevinrich/holodex/commit/726b1a75470b4cadb36d529ac3a6425689579296))
* **enrichment:** provider link badge coverage — templates, _source_url fallback, film + media (F63) ([#344](https://github.com/whoiskevinrich/holodex/issues/344)) ([1bc88c8](https://github.com/whoiskevinrich/holodex/commit/1bc88c804ebdd748fdcd52d80e7ae649513b093b))
* **enrich:** structured resolve hints — opt-in fields/filename/query_source, residue rule, searched[] caption ([1a1d63a](https://github.com/whoiskevinrich/holodex/commit/1a1d63a2a8794e2ab7521a0afd808427b4664729))
* **entity:** clamp long Overview/bio/description text with a chevron toggle ([#305](https://github.com/whoiskevinrich/holodex/issues/305)) ([1ffe1bf](https://github.com/whoiskevinrich/holodex/commit/1ffe1bfcd4e63296ad4af639676c962297c09559))
* **entity:** extract shared PeopleGrid component ([#272](https://github.com/whoiskevinrich/holodex/issues/272)) ([284a9f8](https://github.com/whoiskevinrich/holodex/commit/284a9f8428ed22cc078a4456c501e450b65b4e4c))
* **entity:** extract shared TagLinkChip component ([#270](https://github.com/whoiskevinrich/holodex/issues/270)) ([b201207](https://github.com/whoiskevinrich/holodex/commit/b201207a54c81190246ff3c07d2df3852a4e6613))
* **entity:** people attach/detach + relationship picker (HOLODEX-272) ([#235](https://github.com/whoiskevinrich/holodex/issues/235)) ([5fdb0ea](https://github.com/whoiskevinrich/holodex/commit/5fdb0ea283523c4021bddb83e48486cce724457d))
* **extraction:** extract from filename on the media detail page ([#295](https://github.com/whoiskevinrich/holodex/issues/295)) ([4a96084](https://github.com/whoiskevinrich/holodex/commit/4a96084daf5f9af95f9c8efa9264072834ec2e3a))
* **films:** add owner-gated CRUD for film_people_roles ([#262](https://github.com/whoiskevinrich/holodex/issues/262)) ([fd81154](https://github.com/whoiskevinrich/holodex/commit/fd81154ae3a1e059139d1cfc85060ad0de3b7aee))
* **films:** add owner-uploadable poster/thumb images (HOLODEX-280) ([#255](https://github.com/whoiskevinrich/holodex/issues/255)) ([e251135](https://github.com/whoiskevinrich/holodex/commit/e251135fc79400098807d62e84a8ce65ee96818b))
* **films:** entity Films row matches video-card height and lifts on hover ([#336](https://github.com/whoiskevinrich/holodex/issues/336)) ([bc86939](https://github.com/whoiskevinrich/holodex/commit/bc86939ff1a8c037659605880665f2b00d4695cf))
* **films:** implement ADR-086 film provider enrichment (HOLODEX-284) ([#263](https://github.com/whoiskevinrich/holodex/issues/263)) ([939580a](https://github.com/whoiskevinrich/holodex/commit/939580a43b783ff54a5194eaa0b575beeaf912da))
* **films:** provider enrichment on the film detail page (F59) ([#293](https://github.com/whoiskevinrich/holodex/issues/293)) ([0a32445](https://github.com/whoiskevinrich/holodex/commit/0a32445a0e0899f74823053657b00ed1e551f0ef))
* **films:** refuse a portrait image for the film banner role (landscape guard) ([#338](https://github.com/whoiskevinrich/holodex/issues/338)) ([6a8b875](https://github.com/whoiskevinrich/holodex/commit/6a8b875c49a8f8d15f2e80e159166d489f2a07f8))
* **identity:** entity identity card — reference handle, unified external ids, films in the spine, edition, display name (F60) ([#332](https://github.com/whoiskevinrich/holodex/issues/332)) ([28e2540](https://github.com/whoiskevinrich/holodex/commit/28e2540d9068c6ea461bb8d0f7980038b573ccc4))
* **identity:** flag near-misses in real time on alias add/merge/rename ([#296](https://github.com/whoiskevinrich/holodex/issues/296)) ([814d5ba](https://github.com/whoiskevinrich/holodex/commit/814d5bab9b234ef4c86fa127a04b12476c7020d2))
* **media:** collapse empty Films/People sections and move the scene number onto the poster ([#308](https://github.com/whoiskevinrich/holodex/issues/308)) ([f458762](https://github.com/whoiskevinrich/holodex/commit/f4587621475af7fc52debe68feed7f00a2c23366))
* **media:** denote the parts of a multi-file media with a part field ([#340](https://github.com/whoiskevinrich/holodex/issues/340)) ([5bc1020](https://github.com/whoiskevinrich/holodex/commit/5bc10206c55e9e23cff29c3714a9ab62c214d0d4))
* **media:** fire-and-forget writeback with page-level status ([#303](https://github.com/whoiskevinrich/holodex/issues/303)) ([4dc2e51](https://github.com/whoiskevinrich/holodex/commit/4dc2e51dee9251baec57f31b656123aa16d9db78))
* **media:** move the file block and shelves, give visitors the field values back ([#321](https://github.com/whoiskevinrich/holodex/issues/321)) ([4f49d29](https://github.com/whoiskevinrich/holodex/commit/4f49d29acae4bd508c3e53e27cdafad40e574e9a))
* **media:** move, trim, and fold the Metadata section ([#300](https://github.com/whoiskevinrich/holodex/issues/300)) ([3a7b335](https://github.com/whoiskevinrich/holodex/commit/3a7b33598e65df6bf917678bc01048f9d47ed784))
* **people:** person hover card — headshot, age, counts, aliases and links beside every person link (F68) ([#369](https://github.com/whoiskevinrich/holodex/issues/369)) ([1468d29](https://github.com/whoiskevinrich/holodex/commit/1468d2916d66280ac99794cc99fe4298eb3029e3))
* **person:** move bio into hero header row ([#284](https://github.com/whoiskevinrich/holodex/issues/284)) ([3665970](https://github.com/whoiskevinrich/holodex/commit/36659707c88ae19ffd002867ac85603e71be8381))
* **playlists:** video playlists — container + membership, two producers, next-up on a persistent player (F69) ([#375](https://github.com/whoiskevinrich/holodex/issues/375)) ([ce36cbb](https://github.com/whoiskevinrich/holodex/commit/ce36cbbe3ce9c5b7929affd0dcaa5b8421f39cb0))
* **search:** fold films into backend Search(), drop frontend merge shim ([#261](https://github.com/whoiskevinrich/holodex/issues/261)) ([565ece8](https://github.com/whoiskevinrich/holodex/commit/565ece86117200357163dfbe114391b576d69319))
* **status:** dismiss handled failures from the Recent failures callout ([#354](https://github.com/whoiskevinrich/holodex/issues/354)) ([f8e7e8a](https://github.com/whoiskevinrich/holodex/commit/f8e7e8affa742ebeb4dcbbc757739fc21b85b2e3))
* **studios:** add StudioLinkCard for Media and Film detail pages ([#269](https://github.com/whoiskevinrich/holodex/issues/269)) ([e546255](https://github.com/whoiskevinrich/holodex/commit/e5462557e1519aa82b92dd1f9128c7f20bad992a))
* **studios:** list rows draw the studio logo; halo behind studio/film images, no plate ([#370](https://github.com/whoiskevinrich/holodex/issues/370)) ([26f6101](https://github.com/whoiskevinrich/holodex/commit/26f61018f9c6fb9fbee855ad8855dd5315f9d0d3))
* **studios:** show the studio logo on the Film and Media detail pages ([#342](https://github.com/whoiskevinrich/holodex/issues/342)) ([530a2d9](https://github.com/whoiskevinrich/holodex/commit/530a2d9141264091bd247c93afaaa1f3b02418b3))
* **theming:** instance skin — owner-set skin, Appearance tab, custom palette (F67) ([#365](https://github.com/whoiskevinrich/holodex/issues/365)) ([5eebfdc](https://github.com/whoiskevinrich/holodex/commit/5eebfdc7368f4e56a714ee5e8596f466bfd70cae))
* **thumbnail:** two-tier video poster resolution ([#213](https://github.com/whoiskevinrich/holodex/issues/213)) ([35aadbf](https://github.com/whoiskevinrich/holodex/commit/35aadbfa40f528782a5ccd14d7d7c05b4d8a661b))
* **video:** composite-key collision check on title edit ([#230](https://github.com/whoiskevinrich/holodex/issues/230)) ([4483f14](https://github.com/whoiskevinrich/holodex/commit/4483f14e09dfd37da0cf236a1b0058e910ed9b16))
* **video:** studio relationship-edit popover ([#231](https://github.com/whoiskevinrich/holodex/issues/231)) ([2cba341](https://github.com/whoiskevinrich/holodex/commit/2cba341358445872da90c5f69471cb3d6c8441a1))
* **web:** media list density slider, drop tags and Categories facet ([#211](https://github.com/whoiskevinrich/holodex/issues/211)) ([1eda42d](https://github.com/whoiskevinrich/holodex/commit/1eda42d8e86f745a7831346e91ed024038112e0f))
* **web:** owner-mode video editing — people/studio linking, commentary, poster upload ([#212](https://github.com/whoiskevinrich/holodex/issues/212)) ([0da259a](https://github.com/whoiskevinrich/holodex/commit/0da259ab4f49526f27c59bbe1b4c20bcc5ef97ba))
* **web:** page-scoped hotkeys — e refresh enrichment, f file writeback, ? sheet (F62) ([#343](https://github.com/whoiskevinrich/holodex/issues/343)) ([ce1daaf](https://github.com/whoiskevinrich/holodex/commit/ce1daafda5208fb698645fbe31152e9c2b157425))
* **web:** Poster View for the People list page (F55) ([#215](https://github.com/whoiskevinrich/holodex/issues/215)) ([c09ac95](https://github.com/whoiskevinrich/holodex/commit/c09ac954282ae9befa1107e38d87441cb3027b8d))
* **writeback:** dialog becomes the cockpit — applied vs. on file with a per-row source chooser ([#359](https://github.com/whoiskevinrich/holodex/issues/359)) ([4495698](https://github.com/whoiskevinrich/holodex/commit/4495698265c45208cb204064b780733d78aaab7c))
* **writeback:** dialog shows every chooser — no undecided fold, no change toggle, wider on desktop ([#372](https://github.com/whoiskevinrich/holodex/issues/372)) ([bdb1f9c](https://github.com/whoiskevinrich/holodex/commit/bdb1f9c5faf5073d1d348f98fd6eec62ef06d6e5))
* **writeback:** poster row as an image-tile chooser + ledger-witnessed image sync ([#364](https://github.com/whoiskevinrich/holodex/issues/364)) ([87a9e99](https://github.com/whoiskevinrich/holodex/commit/87a9e99deabbdaf843235eb6b764fc03198982ef))


### 🐛 Bug Fixes

* **api:** lock the People curation-relink write to close a concurrent-edit race ([#241](https://github.com/whoiskevinrich/holodex/issues/241)) ([44486cf](https://github.com/whoiskevinrich/holodex/commit/44486cf69e8828212b3c7d5dcd8ba7dd8d35a50d))
* **api:** marshal empty list responses as [] not null ([#236](https://github.com/whoiskevinrich/holodex/issues/236)) ([14a0527](https://github.com/whoiskevinrich/holodex/commit/14a0527b66c157f1424a58602a2cd75693419057))
* **curation:** keep Save/Cancel on screen in the long-text source editor ([#355](https://github.com/whoiskevinrich/holodex/issues/355)) ([7952df3](https://github.com/whoiskevinrich/holodex/commit/7952df309695a73362e209bb07d9323671e3b3bb))
* **curation:** let a long field value wrap instead of widening the page ([#316](https://github.com/whoiskevinrich/holodex/issues/316)) ([8cebb82](https://github.com/whoiskevinrich/holodex/commit/8cebb829055e3224b953efc191044234ec7ddd12))
* **enrichment:** never auto-apply on "Re-match…" — always show the picker list ([#356](https://github.com/whoiskevinrich/holodex/issues/356)) ([8735dc6](https://github.com/whoiskevinrich/holodex/commit/8735dc60bb00ef623de2f03fca3df27cdb0d7076))
* **enrich:** reject malformed _studio_external_ids sidecar values ([#239](https://github.com/whoiskevinrich/holodex/issues/239)) ([3f80452](https://github.com/whoiskevinrich/holodex/commit/3f8045227af1b919e9dd7a96d1e572bf96fd1d5a))
* **enrich:** tell the owner when a cleared provider's values still live in the file ([#326](https://github.com/whoiskevinrich/holodex/issues/326)) ([8ee06ec](https://github.com/whoiskevinrich/holodex/commit/8ee06eca5261bd2d8ee79be8721df0d0c07a928e))
* **entities:** studios/people toolbar wraps at narrow widths instead of overflowing the viewport ([#374](https://github.com/whoiskevinrich/holodex/issues/374)) ([45fd3e9](https://github.com/whoiskevinrich/holodex/commit/45fd3e91202d46a67460cf07cc3b09c847bc080a))
* **entity:** address PR [#229](https://github.com/whoiskevinrich/holodex/issues/229) code review findings for name-edit mechanism (HOLODEX-269) ([#233](https://github.com/whoiskevinrich/holodex/issues/233)) ([51afca4](https://github.com/whoiskevinrich/holodex/commit/51afca4f3a0fc91562ce0fd4da838da3447e4024))
* **films:** address xhigh code-review findings on studio cascade ([#259](https://github.com/whoiskevinrich/holodex/issues/259)) ([773695f](https://github.com/whoiskevinrich/holodex/commit/773695f5004e0e2793975d679c2f0cdb0a2eb1d4))
* **films:** allow editing a scene number after attach ([#306](https://github.com/whoiskevinrich/holodex/issues/306)) ([656c58c](https://github.com/whoiskevinrich/holodex/commit/656c58c3b7c1e1815f30045f8a1ec5f405c404ae))
* **films:** constrain film detail page to max-w-4xl ([#273](https://github.com/whoiskevinrich/holodex/issues/273)) ([de36f15](https://github.com/whoiskevinrich/holodex/commit/de36f15e0c4e0ce18369d4c1c6aa14dd09450c58))
* **films:** default bulk-attach search to film title, allow unnumbered scenes ([#280](https://github.com/whoiskevinrich/holodex/issues/280)) ([edf7f4d](https://github.com/whoiskevinrich/holodex/commit/edf7f4d9b4341c113a0a3b8adcc5adc66945720d))
* **films:** fix empty candidate list in bulk-attach dialog ([#279](https://github.com/whoiskevinrich/holodex/issues/279)) ([72d4c0e](https://github.com/whoiskevinrich/holodex/commit/72d4c0ec9efe3ae284a96165fe3a3aa2fb9825be))
* **films:** hide full-film videos from list surfaces (RD6) ([#258](https://github.com/whoiskevinrich/holodex/issues/258)) ([d647f35](https://github.com/whoiskevinrich/holodex/commit/d647f35beca00e426b71cce13283e5a246e74c4c))
* **film:** show and edit poster in the header, remove Images section ([#292](https://github.com/whoiskevinrich/holodex/issues/292)) ([b0eb6c4](https://github.com/whoiskevinrich/holodex/commit/b0eb6c4030b655cf7d0c71eea6d28dbcf3a63dd4))
* **films:** make Remove clear a provider-sourced banner/poster too ([#339](https://github.com/whoiskevinrich/holodex/issues/339)) ([fc192f2](https://github.com/whoiskevinrich/holodex/commit/fc192f2f339b799a5166faa3ea9861a3e61c847d))
* **films:** match media page's Tags section styling ([#278](https://github.com/whoiskevinrich/holodex/issues/278)) ([0fc6ba7](https://github.com/whoiskevinrich/holodex/commit/0fc6ba7bd17af14b96a66f18e4fd09707c1e2112))
* **films:** move the description into the rail, one rendering for owner and visitor ([#324](https://github.com/whoiskevinrich/holodex/issues/324)) ([2c3092c](https://github.com/whoiskevinrich/holodex/commit/2c3092c18a907df45635b38f5584146a20f86a6b))
* **films:** show film posters in the person/studio/tag Films row ([#335](https://github.com/whoiskevinrich/holodex/issues/335)) ([de9f9be](https://github.com/whoiskevinrich/holodex/commit/de9f9be83a8709bcf431ac8c58383e75fbc7ed4a))
* **geometry:** stop at the first refused connection instead of scoring a dead server ([#334](https://github.com/whoiskevinrich/holodex/issues/334)) ([5cec9b0](https://github.com/whoiskevinrich/holodex/commit/5cec9b02f8c906d0210662d2c327e60fcef3f1c9))
* **identity:** drop stale/weak matches from the Duplicates review queue ([#294](https://github.com/whoiskevinrich/holodex/issues/294)) ([59f03b8](https://github.com/whoiskevinrich/holodex/commit/59f03b8fb7942c354f82f3f9e843ef3aea6b9687))
* **images:** keep transparency — PNG for non-opaque entity images instead of flattening to JPEG ([#341](https://github.com/whoiskevinrich/holodex/issues/341)) ([0ebf20e](https://github.com/whoiskevinrich/holodex/commit/0ebf20ef371e90abdf586e444c56e774f724ac00))
* **layout:** guard entity headings and the header against overflow ([#315](https://github.com/whoiskevinrich/holodex/issues/315)) ([029d14e](https://github.com/whoiskevinrich/holodex/commit/029d14e3c2b4abfef35189b63b9df18a383f0f9f))
* **layout:** guard stage-grid's single-column branch with minmax(0, 1fr) ([#314](https://github.com/whoiskevinrich/holodex/issues/314)) ([9f322f3](https://github.com/whoiskevinrich/holodex/commit/9f322f3c177b0417247b3bdfe01da8b34b31dd71))
* **media:** keep polling a pending writeback until it settles instead of giving up at 120 s ([#357](https://github.com/whoiskevinrich/holodex/issues/357)) ([413a397](https://github.com/whoiskevinrich/holodex/commit/413a3970d726e492c2eb19e2707db67d21433248))
* **media:** render the owner's Overview like the visitor's, pencil opens the source editor ([#322](https://github.com/whoiskevinrich/holodex/issues/322)) ([4cd89a0](https://github.com/whoiskevinrich/holodex/commit/4cd89a040b378b8aaf1453a5512812347ea964f5))
* **media:** settle the writeback poll on an HTTP-status refusal instead of stranding the badge ([#358](https://github.com/whoiskevinrich/holodex/issues/358)) ([d073c45](https://github.com/whoiskevinrich/holodex/commit/d073c45603cfc8faf752132e69248ff6eb737df7))
* **nav:** swap owner-view toggle and owner hub link order ([#287](https://github.com/whoiskevinrich/holodex/issues/287)) ([d31f958](https://github.com/whoiskevinrich/holodex/commit/d31f958be0e3d2fd077926463a8e465834a54cdb))
* **people:** don't wipe video_people links when actors/director unmapped ([#216](https://github.com/whoiskevinrich/holodex/issues/216)) ([a1a52ac](https://github.com/whoiskevinrich/holodex/commit/a1a52acb6513c78a6166725581cc157181bc6cca))
* **people:** hover card stays below when it fits neither side instead of clipping off the top ([#376](https://github.com/whoiskevinrich/holodex/issues/376)) ([33e6607](https://github.com/whoiskevinrich/holodex/commit/33e66076ee6cede77a33899f62d50f1381ca00d6))
* **people:** link embedded person tags on first import and always split comma-joined names ([#348](https://github.com/whoiskevinrich/holodex/issues/348)) ([bb3a54b](https://github.com/whoiskevinrich/holodex/commit/bb3a54bd152b0392bfcf534d26b13749b9fd717a))
* **people:** version the Cast grid poster URL so a replaced poster is not pinned by the immutable cache ([#353](https://github.com/whoiskevinrich/holodex/issues/353)) ([63f376a](https://github.com/whoiskevinrich/holodex/commit/63f376a6f1d8f313a40d3cb171aa7eb9febf928b))
* **person:** add legibility scrim behind bio when a banner is set ([#290](https://github.com/whoiskevinrich/holodex/issues/290)) ([a1007f5](https://github.com/whoiskevinrich/holodex/commit/a1007f598eac9c537e0dde9257bafbda250f3531))
* **person:** bring hero images to front on hover ([#283](https://github.com/whoiskevinrich/holodex/issues/283)) ([cafc82d](https://github.com/whoiskevinrich/holodex/commit/cafc82dcdf54a19b3c9385791beabc941b6996f8))
* **person:** keep bio readable over banner, stop banner hover-raise ([#285](https://github.com/whoiskevinrich/holodex/issues/285)) ([c3b7314](https://github.com/whoiskevinrich/holodex/commit/c3b73149a7bd1b05a9a1e43e9a1f93180a0b09fc))
* **person:** remove aliases search-text helper line ([#289](https://github.com/whoiskevinrich/holodex/issues/289)) ([02ee672](https://github.com/whoiskevinrich/holodex/commit/02ee67204395949865e5f0205cfe6362a4f4652e))
* **person:** remove All-people backlink from person detail page ([#286](https://github.com/whoiskevinrich/holodex/issues/286)) ([bb1c73a](https://github.com/whoiskevinrich/holodex/commit/bb1c73a46ba6098f876de6d0c34448174e5f82f5))
* **person:** swap Details and Aliases section order ([#291](https://github.com/whoiskevinrich/holodex/issues/291)) ([e428286](https://github.com/whoiskevinrich/holodex/commit/e4282861b59352cde6684d4d7da212f2f1eba31d))
* **provider-tmdb:** declare every asset kind the enrich builders emit ([#302](https://github.com/whoiskevinrich/holodex/issues/302)) ([6029d62](https://github.com/whoiskevinrich/holodex/commit/6029d62c63ccc7ae9329a3203b0b3e20c8edf892))
* **resolver:** report in_sync as unknown when nothing reads the written tag back ([#310](https://github.com/whoiskevinrich/holodex/issues/310)) ([fa4667a](https://github.com/whoiskevinrich/holodex/commit/fa4667a522e4c21b96d30b5bf54b352166159671))
* **security:** gate provider image downloads and image_url rendering behind the asset-host allowlist ([#238](https://github.com/whoiskevinrich/holodex/issues/238)) ([73797ce](https://github.com/whoiskevinrich/holodex/commit/73797cecbc2bb5b5640369ba32c8feb5c2f1f3e4))
* **studios:** don't wipe/prune video_studios links when studio unmapped ([#217](https://github.com/whoiskevinrich/holodex/issues/217)) ([8f126ad](https://github.com/whoiskevinrich/holodex/commit/8f126ada611762c6657ae43ac6cfb6891a22896a))
* **studios:** draw the studio logo bare on the page and drop the caption beside a wordmark ([#349](https://github.com/whoiskevinrich/holodex/issues/349)) ([70577fd](https://github.com/whoiskevinrich/holodex/commit/70577fdada88441869039c9fee7c1ba00c56f7bd))
* **studio:** show studio add-affordance on media page when unset ([#260](https://github.com/whoiskevinrich/holodex/issues/260)) ([e689966](https://github.com/whoiskevinrich/holodex/commit/e68996654587548f5171c7824d08fbd6558bbd3c))
* **theming:** restore AA contrast for Cinémathèque's warn-ink (HOLODEX-324) ([#304](https://github.com/whoiskevinrich/holodex/issues/304)) ([c5c6302](https://github.com/whoiskevinrich/holodex/commit/c5c630214e8ccfb1fbb430b8a33e21f549f3f149))
* **ui:** hide the expand chevron when the text does not clamp ([#319](https://github.com/whoiskevinrich/holodex/issues/319)) ([64d1a89](https://github.com/whoiskevinrich/holodex/commit/64d1a89151a82635daba9c7e0ee68f8de6a09444))
* **ui:** put permanent delete behind a menu instead of beside Move to Trash ([#320](https://github.com/whoiskevinrich/holodex/issues/320)) ([5f8d3c3](https://github.com/whoiskevinrich/holodex/commit/5f8d3c3d687aacefec396e4fb584179860af5852))
* **video:** guard empty long_text values and align dd styling to sibling pages ([#247](https://github.com/whoiskevinrich/holodex/issues/247)) ([60575c2](https://github.com/whoiskevinrich/holodex/commit/60575c24e6dce9de023537ec02637ac626ee4cbf))
* **video:** make Comments editable via overview's long_text replace field ([#245](https://github.com/whoiskevinrich/holodex/issues/245)) ([49f507f](https://github.com/whoiskevinrich/holodex/commit/49f507ff3c3f17255511858b82427a1b622fda7c))
* **video:** move studio above title in owner header, always-visible pencil ([#252](https://github.com/whoiskevinrich/holodex/issues/252)) ([daa78cb](https://github.com/whoiskevinrich/holodex/commit/daa78cbd140ce3f90ec0d73c9a736f932d2eff63))
* **writeback:** cascade video hard-delete to file_writebacks and writeback_queue ([#248](https://github.com/whoiskevinrich/holodex/issues/248)) ([940dc16](https://github.com/whoiskevinrich/holodex/commit/940dc16f159eb7e46e3bd1d2d0a111c358bea928))
* **writeback:** label PNG covers image/png and replace the existing cover on ffmpeg remux ([#351](https://github.com/whoiskevinrich/holodex/issues/351)) ([d275b0a](https://github.com/whoiskevinrich/holodex/commit/d275b0ae7f19cd461b4e582ee2af9d53127d9563))
* **writeback:** select-all undecided now creates a standing decision ([#228](https://github.com/whoiskevinrich/holodex/issues/228)) ([ad5e4df](https://github.com/whoiskevinrich/holodex/commit/ad5e4dfe79c5d47cb06e6ea9da9a1e4f1f14b741))
* **writeback:** show destination file tag and gate unwritable fields ([#237](https://github.com/whoiskevinrich/holodex/issues/237)) ([e5ca901](https://github.com/whoiskevinrich/holodex/commit/e5ca9017cbde34a92fb23485a818bd9d6e93023d))
* **writeback:** undecided provider tile never wrote; poster tiles no longer crop ([#371](https://github.com/whoiskevinrich/holodex/issues/371)) ([51120c2](https://github.com/whoiskevinrich/holodex/commit/51120c26edda752ac06f68e304ba9e710ef34b1b))


### ⚡ Performance

* **api:** reuse locked people-link read for the post-curation relink ([#240](https://github.com/whoiskevinrich/holodex/issues/240)) ([c850955](https://github.com/whoiskevinrich/holodex/commit/c850955dd91604371ffd9ee4865e8e82bd200879))


### 🚜 Refactor

* **categories:** migrate tag chips to shared TagLinkChip ([#271](https://github.com/whoiskevinrich/holodex/issues/271)) ([d148cf7](https://github.com/whoiskevinrich/holodex/commit/d148cf7c329e3974d344f3737a12cdf09593c7ce))
* **entity:** extract shared PosterTile chip for the Films and People rows ([#366](https://github.com/whoiskevinrich/holodex/issues/366)) ([1e41b0e](https://github.com/whoiskevinrich/holodex/commit/1e41b0e0bbbe8f84223d1471684003fdacfa791b))
* **images:** generalize entity-image pipeline across person/studio/film ([#256](https://github.com/whoiskevinrich/holodex/issues/256)) ([6f0f6c5](https://github.com/whoiskevinrich/holodex/commit/6f0f6c59e91e9b1778d7ea6cba468e90b91f500e))
* **media:** move title header above player, drop back-to-library link ([#264](https://github.com/whoiskevinrich/holodex/issues/264)) ([1cd1ae5](https://github.com/whoiskevinrich/holodex/commit/1cd1ae55d1a53762483d7bdf60520e12db0724ec))
* **media:** reorder detail page sections per design handoff ([#277](https://github.com/whoiskevinrich/holodex/issues/277)) ([a3598a3](https://github.com/whoiskevinrich/holodex/commit/a3598a31ee9fc67a500199659016f91514a22d0e))


### 📚 Documentation

* **aliases:** ADR-088 + design handoff for the provider-alias collapse ([#288](https://github.com/whoiskevinrich/holodex/issues/288)) ([025079d](https://github.com/whoiskevinrich/holodex/commit/025079d2fc9ac77877c5351d97ee2f8fc5e71c2b))
* **architecture:** ADR-083 provider-link badge for person/studio ([#226](https://github.com/whoiskevinrich/holodex/issues/226)) ([78fbf1d](https://github.com/whoiskevinrich/holodex/commit/78fbf1dd453b1cc80376cbff23e91dad1848da68))
* **architecture:** Films provider-contract clarification + ADR-086 (film provider enrichment) ([#253](https://github.com/whoiskevinrich/holodex/issues/253)) ([caf5340](https://github.com/whoiskevinrich/holodex/commit/caf53400ca1dec7cf08cbb180f57ea1dd667d77f))
* **contract:** document Film as a first-class provider entity type ([#299](https://github.com/whoiskevinrich/holodex/issues/299)) ([37d49ac](https://github.com/whoiskevinrich/holodex/commit/37d49acf402b6cfff9d4d7d7dcb160b21b199b56))
* **design:** film banner landscape-guard handoff + entity aspect-ratio rule ([#337](https://github.com/whoiskevinrich/holodex/issues/337)) ([40d6071](https://github.com/whoiskevinrich/holodex/commit/40d607194d2f40b4a07c6f63958d4335b356b32f))
* **reference:** add the UI vocabulary ([#323](https://github.com/whoiskevinrich/holodex/issues/323)) ([95b1087](https://github.com/whoiskevinrich/holodex/commit/95b10876f803f327b51a3eae4114da6099e30398))
* **specs:** entity completeness score (F55) ([#222](https://github.com/whoiskevinrich/holodex/issues/222)) ([bf32940](https://github.com/whoiskevinrich/holodex/commit/bf3294095a3619b66d6982e4f0a8f3c596d0e67c))
* **specs:** F61 candidates[].detail — revealable per-candidate record summary ([#333](https://github.com/whoiskevinrich/holodex/issues/333)) ([b834893](https://github.com/whoiskevinrich/holodex/commit/b834893b58e9204ccb62a43498bf6f821d5a10f8))
* **specs:** fix three dead in-page anchors in the provider hand-off specs ([#301](https://github.com/whoiskevinrich/holodex/issues/301)) ([9a7c4db](https://github.com/whoiskevinrich/holodex/commit/9a7c4dbaa8731b417af935eab0514acdfa994841))
* **specs:** resolve F32 video-credits link mechanism + dedup scope ([#219](https://github.com/whoiskevinrich/holodex/issues/219)) ([4bdb977](https://github.com/whoiskevinrich/holodex/commit/4bdb977db8759a653d21b0b8b123808f216da679))
* **specs:** state the never-your-own-page rule on the website/homepage field rows ([#345](https://github.com/whoiskevinrich/holodex/issues/345)) ([84010b1](https://github.com/whoiskevinrich/holodex/commit/84010b10422c115cf72b13f2d0b17d72dc3c2448))
* **specs:** tag detail hierarchy & category controls ([#221](https://github.com/whoiskevinrich/holodex/issues/221)) ([4ebfbc0](https://github.com/whoiskevinrich/holodex/commit/4ebfbc016a962ca47ad4006cd95a62d8cb87331a))
* **specs:** two-tier field editing model (F56) ([#227](https://github.com/whoiskevinrich/holodex/issues/227)) ([74de929](https://github.com/whoiskevinrich/holodex/commit/74de929954399924d1bb03e06bb39d8efd462314))
* **specs:** unify nav search with per-page live filtering ([#209](https://github.com/whoiskevinrich/holodex/issues/209)) ([27a585d](https://github.com/whoiskevinrich/holodex/commit/27a585d6e447ba9ac242c8222d07528c6886c7a1))


### 🧪 Testing

* **geometry:** assert the Enrich picker's stressed "Searched" caption ([#328](https://github.com/whoiskevinrich/holodex/issues/328)) ([24b56aa](https://github.com/whoiskevinrich/holodex/commit/24b56aa97fc419e1ed3c2357e3529915e4cd4bcf))

## [1.15.0](https://github.com/whoiskevinrich/holodex/compare/v1.14.1...v1.15.0) (2026-08-04)


### 🚀 Features

* **graphify:** commit knowledge-graph output, relabel community 357 ([#201](https://github.com/whoiskevinrich/holodex/issues/201)) ([2c2c77c](https://github.com/whoiskevinrich/holodex/commit/2c2c77c7edfa857ed314395a352f97e36b14507a))
* **tags:** create affordance for tags and categories ([#197](https://github.com/whoiskevinrich/holodex/issues/197)) ([1306729](https://github.com/whoiskevinrich/holodex/commit/1306729d0801710738ac3410c518ddad78c4a276))
* **tags:** tag categories ([#194](https://github.com/whoiskevinrich/holodex/issues/194)) ([9e586ab](https://github.com/whoiskevinrich/holodex/commit/9e586abfc5b47cce986e2ec0a5a10ab615f3e59d))
* **tags:** tag writeback exclusion ([#193](https://github.com/whoiskevinrich/holodex/issues/193)) ([dab6851](https://github.com/whoiskevinrich/holodex/commit/dab6851734cccc89906867d68ed4b8d6f3416e6f))
* **web:** restore scroll position on entity video lists ([#208](https://github.com/whoiskevinrich/holodex/issues/208)) ([692ff34](https://github.com/whoiskevinrich/holodex/commit/692ff349d24345930b4b8332af5602e9f556822e))


### 🐛 Bug Fixes

* **tags:** dismiss listener runs in bubble phase, closing menu items before they act ([#195](https://github.com/whoiskevinrich/holodex/issues/195)) ([63aead1](https://github.com/whoiskevinrich/holodex/commit/63aead16454261e86a2c4c984c1600bb641f31fe))
* **tags:** lower-case tag entity names in storage and identity resolution ([#196](https://github.com/whoiskevinrich/holodex/issues/196)) ([432cda7](https://github.com/whoiskevinrich/holodex/commit/432cda77fb30f716a380d2271c2ad4003becf129))
* **tags:** sync genre writeback display with attached tags ([#202](https://github.com/whoiskevinrich/holodex/issues/202)) ([a88f087](https://github.com/whoiskevinrich/holodex/commit/a88f0874b7219c7f17ed819025e3b5d2146fbc1c))


### 📚 Documentation

* **tags:** document F50 genre-to-tag materialization for operators ([#189](https://github.com/whoiskevinrich/holodex/issues/189)) ([7f2d598](https://github.com/whoiskevinrich/holodex/commit/7f2d598f27dd9e65c499b2fd434fb6e45e784fef))


### ⚙️ CI / Build

* **commit-type:** add advisory check for docs/chore-typed PRs touching non-doc code ([#191](https://github.com/whoiskevinrich/holodex/issues/191)) ([43a4ccd](https://github.com/whoiskevinrich/holodex/commit/43a4ccd5d2e9c1fb410f6768417632116dab2c9e))

## [1.14.1](https://github.com/whoiskevinrich/holodex/compare/v1.14.0...v1.14.1) (2026-07-30)


### 📚 Documentation

* **architecture:** fix stale ADR-008 cross-reference in ADR-004 ([#185](https://github.com/whoiskevinrich/holodex/issues/185)) ([f7bd61b](https://github.com/whoiskevinrich/holodex/commit/f7bd61b93a14343473e36c39fd2fce179d9b3096))
* **tags:** F50 spec + ADR-075 — tag governance and video enrichment ([#187](https://github.com/whoiskevinrich/holodex/issues/187)) ([f4ec870](https://github.com/whoiskevinrich/holodex/commit/f4ec870eaa7189d61dde08cda6c033b07c716707))

## [1.14.0](https://github.com/whoiskevinrich/holodex/compare/v1.13.2...v1.14.0) (2026-07-29)


### 🚀 Features

* **fields:** let a canonical field claim a provider's differently-named key ([#182](https://github.com/whoiskevinrich/holodex/issues/182)) ([4086013](https://github.com/whoiskevinrich/holodex/commit/4086013a7e955d80d589d0c780254ebbb0d4e59e))


### 🐛 Bug Fixes

* **web:** pre-check only out-of-sync fields in the writeback dialog ([#176](https://github.com/whoiskevinrich/holodex/issues/176)) ([1bcf99c](https://github.com/whoiskevinrich/holodex/commit/1bcf99ca2bcee8a6a847c5589e55729a601d305e))
* **writeback:** refresh the file baseline after a write ([#177](https://github.com/whoiskevinrich/holodex/issues/177)) ([339559c](https://github.com/whoiskevinrich/holodex/commit/339559c7b514218dad4eb2509c29fc129c703d19))


### 🚜 Refactor

* **web:** group components into feature subfolders ([#174](https://github.com/whoiskevinrich/holodex/issues/174)) ([dbbbd52](https://github.com/whoiskevinrich/holodex/commit/dbbbd52e614848ab4b41925dc8f8049594d36f6d))


### 📚 Documentation

* **design:** handoff for the media page sync-verb and render-once restructure ([#181](https://github.com/whoiskevinrich/holodex/issues/181)) ([2f2a01f](https://github.com/whoiskevinrich/holodex/commit/2f2a01f82460cd10eda8a5eac39ce5ec76846dd5))

## [1.13.2](https://github.com/whoiskevinrich/holodex/compare/v1.13.1...v1.13.2) (2026-07-26)


### 🐛 Bug Fixes

* **writeback:** clarify current vs incoming values in the writeback modal ([#172](https://github.com/whoiskevinrich/holodex/issues/172)) ([02cffc5](https://github.com/whoiskevinrich/holodex/commit/02cffc5fa49d6d497b505ff0b5f5ccc2e4f759a4))

## [1.13.1](https://github.com/whoiskevinrich/holodex/compare/v1.13.0...v1.13.1) (2026-07-26)


### 🐛 Bug Fixes

* **thumbnail:** scale embedded cover art to THUMBNAIL_WIDTH ([#170](https://github.com/whoiskevinrich/holodex/issues/170)) ([ee1f331](https://github.com/whoiskevinrich/holodex/commit/ee1f33179c9bf1225753ed275de52783dfdc903b))

## [1.13.0](https://github.com/whoiskevinrich/holodex/compare/v1.12.1...v1.13.0) (2026-07-26)


### 🚀 Features

* **activity:** attribute job runs to their entity and revert by batch column ([97ee991](https://github.com/whoiskevinrich/holodex/commit/97ee9917fb1e1bab393712759e49940d36be9319))
* **activity:** per-kind job-history digest as the default status view ([#166](https://github.com/whoiskevinrich/holodex/issues/166)) ([57daadc](https://github.com/whoiskevinrich/holodex/commit/57daadc6b1e419019877c189b01512d674f09b73))


### 🐛 Bug Fixes

* **ci:** measure release-candidate freshness per image, not against main ([#164](https://github.com/whoiskevinrich/holodex/issues/164)) ([f7fe7ac](https://github.com/whoiskevinrich/holodex/commit/f7fe7ac7dd333b15021f29dffb7270bd41dd9c91))
* **enrich:** render raw-enrichment poster images and log dropped non-person assets ([#169](https://github.com/whoiskevinrich/holodex/issues/169)) ([9dfcfe3](https://github.com/whoiskevinrich/holodex/commit/9dfcfe3a80b3a4fd046076e2b0be27ee4615b311))
* **web:** paint job history without waiting on the activity read-model ([d6a0c28](https://github.com/whoiskevinrich/holodex/commit/d6a0c2845c9fad820174488a91496509299886df))


### ⚙️ CI / Build

* guard against duplicate ADR numbers ([#165](https://github.com/whoiskevinrich/holodex/issues/165)) ([9ccbdc2](https://github.com/whoiskevinrich/holodex/commit/9ccbdc2f0fbdaf975949330bcf0ab6c941cca3c5))
* **release:** canary the release candidate, promote by retagging the same digest ([e8120b9](https://github.com/whoiskevinrich/holodex/commit/e8120b9d1bdb87a3041ec7acef4b4ebf528c6be2))

## [1.12.1](https://github.com/whoiskevinrich/holodex/compare/v1.12.0...v1.12.1) (2026-07-22)


### 🐛 Bug Fixes

* **extract:** drop numeric/date/resolution values from people extraction ([#153](https://github.com/whoiskevinrich/holodex/issues/153)) ([40cf762](https://github.com/whoiskevinrich/holodex/commit/40cf762fcd0c7361c24c2fc60bedc059566e3afc))
* **extraction:** co-locate row staging control and pin the commit bar ([#156](https://github.com/whoiskevinrich/holodex/issues/156)) ([5770363](https://github.com/whoiskevinrich/holodex/commit/5770363f014ffd6d5fb8520348557d50c26987eb))
* **web:** shared button treatments and text-muted disabled contrast ([#158](https://github.com/whoiskevinrich/holodex/issues/158)) ([ca6185b](https://github.com/whoiskevinrich/holodex/commit/ca6185bd5c0523b3e209f8f505f0769fa0c230c6))
* **writeback:** stop erasing metadata the batch didn't touch (MKV cover art + tags) ([#157](https://github.com/whoiskevinrich/holodex/issues/157)) ([0db2a18](https://github.com/whoiskevinrich/holodex/commit/0db2a18681edf72c200525e2a193c1ef0ccf3134))


### 📚 Documentation

* **readme:** clarify latest vs edge image tags ([#155](https://github.com/whoiskevinrich/holodex/issues/155)) ([b43b8d9](https://github.com/whoiskevinrich/holodex/commit/b43b8d99c1832208a4a783ba5ce5d8827aa6f4e0))

## [1.12.0](https://github.com/whoiskevinrich/holodex/compare/v1.11.0...v1.12.0) (2026-07-21)


### 🚀 Features

* **extract:** F48 on-demand metadata extraction — docs + all 6 phases ([#148](https://github.com/whoiskevinrich/holodex/issues/148)) ([078626a](https://github.com/whoiskevinrich/holodex/commit/078626a211784f7d8a9409982651d3be9a243d17))


### 🐛 Bug Fixes

* **extract:** multi-person review chips, entity creation on resolve, year misparse ([#152](https://github.com/whoiskevinrich/holodex/issues/152)) ([3cd9345](https://github.com/whoiskevinrich/holodex/commit/3cd93451b7d076c9e5608c30840e18b2642b5115))
* **web:** return to referring page on delete instead of browse root ([#145](https://github.com/whoiskevinrich/holodex/issues/145)) ([fdaebca](https://github.com/whoiskevinrich/holodex/commit/fdaebcaadfc7c9e00e82318d3553263e97045afb))
* **web:** return to referring page on delete instead of browse root ([#146](https://github.com/whoiskevinrich/holodex/issues/146)) ([9149de9](https://github.com/whoiskevinrich/holodex/commit/9149de9ee64abefc666565792b3971966a22c3a4))


### 🚜 Refactor

* **enrichment:** simplify F47 review-workflow follow-up cleanups ([#143](https://github.com/whoiskevinrich/holodex/issues/143)) ([1d35c3b](https://github.com/whoiskevinrich/holodex/commit/1d35c3b15d597664929a370b2a6bc861b8f1d67d))

## [1.11.0](https://github.com/whoiskevinrich/holodex/compare/v1.10.0...v1.11.0) (2026-07-14)


### 🚀 Features

* **enrichment:** review workflow — auto-apply, dismissals, provider refresh (ADR-066) ([#130](https://github.com/whoiskevinrich/holodex/issues/130)) ([f022df1](https://github.com/whoiskevinrich/holodex/commit/f022df1a18936369c306255dcbdb0f51b3f07ca6))


### 📚 Documentation

* **specs:** add age-in-media spec (HOLODEX-173) ([#131](https://github.com/whoiskevinrich/holodex/issues/131)) ([c7d3a81](https://github.com/whoiskevinrich/holodex/commit/c7d3a8154516df259b0b252a1282f4712816c10b))

## [1.10.0](https://github.com/whoiskevinrich/holodex/compare/v1.9.1...v1.10.0) (2026-07-13)


### 🚀 Features

* **enrichment:** emit provider-supplied profile_url on candidates (P1-1) ([#140](https://github.com/whoiskevinrich/holodex/issues/140)) ([f5fbfc9](https://github.com/whoiskevinrich/holodex/commit/f5fbfc99e484583f3e6d0028fbc0c80d61e449c4))


### 🐛 Bug Fixes

* **people:** correct banner ratio to 1600x600, poster-led hero hierarchy ([#136](https://github.com/whoiskevinrich/holodex/issues/136)) ([1a31732](https://github.com/whoiskevinrich/holodex/commit/1a3173269b779ec85c82f5037757aad3cf7c52cf))
* **video-detail:** honor card_layout in related-video shelves ([#132](https://github.com/whoiskevinrich/holodex/issues/132)) ([6157212](https://github.com/whoiskevinrich/holodex/commit/6157212e7cb25de770279c9966259facb91c01ac))


### 📚 Documentation

* **design:** age-in-media cast poster handoff (HOLODEX-173) ([#137](https://github.com/whoiskevinrich/holodex/issues/137)) ([45e9c13](https://github.com/whoiskevinrich/holodex/commit/45e9c13ffd90d7c03768a486edd2abc70758fae2))

## [1.9.1](https://github.com/whoiskevinrich/holodex/compare/v1.9.0...v1.9.1) (2026-07-12)


### 🐛 Bug Fixes

* **jira-sync:** never auto-transition Epic issues ([#128](https://github.com/whoiskevinrich/holodex/issues/128)) ([474bbd7](https://github.com/whoiskevinrich/holodex/commit/474bbd74424beabfd9ad5a6099db6ceaddc8c9a5))
* **metadata-mappings:** fully wire tmdb example config across video/person/studio ([#127](https://github.com/whoiskevinrich/holodex/issues/127)) ([f15f548](https://github.com/whoiskevinrich/holodex/commit/f15f548889f57ff2cb8a1e2d7719fbc9d2e64b63))

## [1.8.0](https://github.com/whoiskevinrich/holodex/compare/v1.7.0...v1.8.0) (2026-07-12)


### 🚀 Features

* **fields:** derived person Age / Age-at-death computed-field engine (F45) ([#115](https://github.com/whoiskevinrich/holodex/issues/115)) ([cf8a42c](https://github.com/whoiskevinrich/holodex/commit/cf8a42ce7ef7b797e46d9ecb8d13c401aa3db04d))
* **flightplan:** ADR-064 + worklog schema + batch-1 hooks (SessionStart, PostToolUse, Stop) ([#119](https://github.com/whoiskevinrich/holodex/issues/119)) ([6947856](https://github.com/whoiskevinrich/holodex/commit/694785649287412327f7babce104fd49ca140d92))


### 🐛 Bug Fixes

* **auth:** restore the way back into owner login ([#118](https://github.com/whoiskevinrich/holodex/issues/118)) ([34728c2](https://github.com/whoiskevinrich/holodex/commit/34728c283da8c5a1e49ad8f6253bad987401bc78))


### ⚡ Performance

* **promotions:** cache field_promotions read path like FieldHints ([#122](https://github.com/whoiskevinrich/holodex/issues/122)) ([dd7c1be](https://github.com/whoiskevinrich/holodex/commit/dd7c1be0e138f9f1f08373065ce0f3baecadcbaf))


### 📚 Documentation

* **conventions:** hide flightplan/agent-tooling commits from changelog via chore type ([#123](https://github.com/whoiskevinrich/holodex/issues/123)) ([efe17d7](https://github.com/whoiskevinrich/holodex/commit/efe17d7c8dde9a1a619ca501566698f455520a61))

## [1.7.0](https://github.com/whoiskevinrich/holodex/compare/v1.6.1...v1.7.0) (2026-07-08)


### 🚀 Features

* **fields:** in-app promote/override for auto-registered enrichment fields (F44) ([#112](https://github.com/whoiskevinrich/holodex/issues/112)) ([7cdd9a7](https://github.com/whoiskevinrich/holodex/commit/7cdd9a7f49ca15d05cac58dfa12ea27f52787021))
* **people:** owner/admin gallery cap bypass, grid + image viewer modals ([#114](https://github.com/whoiskevinrich/holodex/issues/114)) ([6057109](https://github.com/whoiskevinrich/holodex/commit/6057109c34ffb8dbb925c8313a0c610db7572791))

## [1.6.1](https://github.com/whoiskevinrich/holodex/compare/v1.6.0...v1.6.1) (2026-07-07)


### 📚 Documentation

* session-state workflow (idea-to-merge manual + whats-left probe) ([#110](https://github.com/whoiskevinrich/holodex/issues/110)) ([caaae7a](https://github.com/whoiskevinrich/holodex/commit/caaae7aac305b68136af86d1c9514e0d2c5bb134))

## [1.6.0](https://github.com/whoiskevinrich/holodex/compare/v1.5.0...v1.6.0) (2026-07-07)


### 🚀 Features

* **identity:** one-time near-miss review-queue seed (F43 S4) ([#103](https://github.com/whoiskevinrich/holodex/issues/103)) ([6d129b6](https://github.com/whoiskevinrich/holodex/commit/6d129b6c74c66c60856c1a036b20925027282d26))
* **identity:** unified entity name-identity spine (F43) ([#101](https://github.com/whoiskevinrich/holodex/issues/101)) ([1e6b1a8](https://github.com/whoiskevinrich/holodex/commit/1e6b1a8dfb53f330c1568c9f1d8d500a0189e23b))
* **providers/tmdb:** self-host the real TMDB brand icon (HOLODEX-161) ([#100](https://github.com/whoiskevinrich/holodex/issues/100)) ([91b10ad](https://github.com/whoiskevinrich/holodex/commit/91b10adcf862b453174637bd3c6c46360038183f))
* **web:** collapse enrich/clear buttons into provider chips (HOLODEX-136) ([#97](https://github.com/whoiskevinrich/holodex/issues/97)) ([5b35c35](https://github.com/whoiskevinrich/holodex/commit/5b35c35e3724d3ce17dcc271ad9f7cbf688173cd))
* **web:** nationality flag beside the person name ([#102](https://github.com/whoiskevinrich/holodex/issues/102)) ([1121811](https://github.com/whoiskevinrich/holodex/commit/1121811f7f4f73d9e6df5e129f6937a0a490cdf4))
* **web:** website field as provider icon + hostname (HOLODEX-137) ([#98](https://github.com/whoiskevinrich/holodex/issues/98)) ([708d05d](https://github.com/whoiskevinrich/holodex/commit/708d05d856c84f1f5cf27bc22cd4487d6a646fb7))

## [1.5.0](https://github.com/whoiskevinrich/holodex/compare/v1.4.0...v1.5.0) (2026-07-05)


### 🚀 Features

* **enrich:** accept provider-sourced WebP images (F42) ([#94](https://github.com/whoiskevinrich/holodex/issues/94)) ([c7a60c8](https://github.com/whoiskevinrich/holodex/commit/c7a60c878a70ee1146edc47ea2bfddae7b3b2641))
* **enrich:** provider field render hints + non-canonical auto-registration (F39) ([e3d6382](https://github.com/whoiskevinrich/holodex/commit/e3d63825d27713ff9b510eacd87ec790c4778f94))
* **enrich:** self-hosted provider brand icon (ADR-059) ([#95](https://github.com/whoiskevinrich/holodex/issues/95)) ([435da9c](https://github.com/whoiskevinrich/holodex/commit/435da9cf07d41fc3701472b826015c1fb27bcd80))
* **studios:** self-host studio logo instead of hotlinking the provider CDN ([#91](https://github.com/whoiskevinrich/holodex/issues/91)) ([ea48319](https://github.com/whoiskevinrich/holodex/commit/ea48319ed7732ab4f5ee80b6babb8dd4b4e23d22))


### 🐛 Bug Fixes

* **web:** auto-recover authed polls from ForwardAuth session expiry ([#84](https://github.com/whoiskevinrich/holodex/issues/84)) ([e88d075](https://github.com/whoiskevinrich/holodex/commit/e88d075584c7039b34a7839e9e5fe4538a6fb093))


### 📚 Documentation

* **architecture:** ADR-056 — Jira transitions via REST API ([#92](https://github.com/whoiskevinrich/holodex/issues/92)) ([6b434fc](https://github.com/whoiskevinrich/holodex/commit/6b434fcd5deb197e4b393f9e2cfdfce4caf51e37))
* correct enrichment-provider docs in CLAUDE.md ([#88](https://github.com/whoiskevinrich/holodex/issues/88)) ([1ce0759](https://github.com/whoiskevinrich/holodex/commit/1ce07590bdb4b23b35abf6153c2ef2da8311591c))
* F39 owner person + studio media linking (spec + ADR-056 + design + tests) ([#93](https://github.com/whoiskevinrich/holodex/issues/93)) ([8f71c09](https://github.com/whoiskevinrich/holodex/commit/8f71c09f2ff6dd09ac91622c27facadc8368a098))

## [1.4.0](https://github.com/whoiskevinrich/holodex/compare/v1.3.1...v1.4.0) (2026-07-04)


### 🚀 Features

* **browse:** entity-backed studio filter via ?studio_id (F38) ([#81](https://github.com/whoiskevinrich/holodex/issues/81)) ([3bb486f](https://github.com/whoiskevinrich/holodex/commit/3bb486f4800ae0c2d550c047ca518345dd5a9e74))
* **enrich:** per-provider match/enrich/clear UI on media + people detail ([#79](https://github.com/whoiskevinrich/holodex/issues/79)) ([726721c](https://github.com/whoiskevinrich/holodex/commit/726721c52e3f6d6e5afa006ede8cf093a3541ae3))
* **enrich:** TMDB studio company enrichment (F38 S3) ([#82](https://github.com/whoiskevinrich/holodex/issues/82)) ([b900b9f](https://github.com/whoiskevinrich/holodex/commit/b900b9fc39d135c785e9e968009f44de117f75d5))
* **metadata:** per-field source-of-truth SourceSelect control (F36) ([#71](https://github.com/whoiskevinrich/holodex/issues/71)) ([f0a8545](https://github.com/whoiskevinrich/holodex/commit/f0a8545b194761186201173f7eddeb0260929922))
* **metadata:** unify source-of-truth control on selectable source chips (F36) ([#73](https://github.com/whoiskevinrich/holodex/issues/73)) ([a993022](https://github.com/whoiskevinrich/holodex/commit/a993022169e9775b86a9a90327232c064a4ff38b))
* **people:** person detail on unified source-of-truth model (F37) ([#74](https://github.com/whoiskevinrich/holodex/issues/74)) ([0f5517b](https://github.com/whoiskevinrich/holodex/commit/0f5517b078376b220ed665f6e858a6bba69b2b87))
* **resolver:** inter-provider trust order via provider_trust_order (F36 P1-2) ([#78](https://github.com/whoiskevinrich/holodex/issues/78)) ([f0813fc](https://github.com/whoiskevinrich/holodex/commit/f0813fc90173d7a3c4013850f660634712341b16))
* **resolver:** per-field source-of-truth decisions backend (F36) ([#72](https://github.com/whoiskevinrich/holodex/issues/72)) ([2dc81f0](https://github.com/whoiskevinrich/holodex/commit/2dc81f0994a51b61e496ddfeb87ccddae10894d5))
* **studios:** external-id de-dup via provider company id (ADR-054) ([#76](https://github.com/whoiskevinrich/holodex/issues/76)) ([746a5ac](https://github.com/whoiskevinrich/holodex/commit/746a5ac0e1d71be2e2af88da5ce1ddc7a44336b0))
* **studios:** logo well + monogram in /studios list (F38) ([#83](https://github.com/whoiskevinrich/holodex/issues/83)) ([f1dd03c](https://github.com/whoiskevinrich/holodex/commit/f1dd03cb41d26b02b0ec127e5fbce0c76b069110))


### 🚜 Refactor

* **resolver:** pin BaselineSource contract for entity-agnostic resolution ([#69](https://github.com/whoiskevinrich/holodex/issues/69)) ([8e8884d](https://github.com/whoiskevinrich/holodex/commit/8e8884dc508c965159cd41b767bb95925a38e68d))


### 📚 Documentation

* **architecture:** ADR-055 universal enrichment unique-key invariant ([#80](https://github.com/whoiskevinrich/holodex/issues/80)) ([e779e27](https://github.com/whoiskevinrich/holodex/commit/e779e271792a51c1a1adfe85c9e41567b62fcc93))
* **claude-md:** auto-rename worktree branch to its Jira key on start ([#70](https://github.com/whoiskevinrich/holodex/issues/70)) ([fa84b6a](https://github.com/whoiskevinrich/holodex/commit/fa84b6a07a99fac0ebf74c5163f356c6a0b140bf))
* correct TMDB video field mapping + add CLAUDE.md codebase map ([#77](https://github.com/whoiskevinrich/holodex/issues/77)) ([ab2de60](https://github.com/whoiskevinrich/holodex/commit/ab2de60b92ab84bc4b14c1ed21020ed939dfa966))
* **F36:** per-field source-of-truth decisions (ADR-051) design package ([#66](https://github.com/whoiskevinrich/holodex/issues/66)) ([12a984b](https://github.com/whoiskevinrich/holodex/commit/12a984b649f475a3bee1155dcbfafb21591d5c96))
* Jira ↔ GitHub pipeline integration & Jira-native task tracking ([#67](https://github.com/whoiskevinrich/holodex/issues/67)) ([867aad0](https://github.com/whoiskevinrich/holodex/commit/867aad0c6a9712c253cb4c735ec9724cecc5bedd))
* **specs:** studio entity promotion spec (F38) ([#75](https://github.com/whoiskevinrich/holodex/issues/75)) ([16a621a](https://github.com/whoiskevinrich/holodex/commit/16a621afbc95c12f436812a8bba5772999a7788b))

## [1.3.1](https://github.com/whoiskevinrich/holodex/compare/v1.3.0...v1.3.1) (2026-06-30)


### 🐛 Bug Fixes

* **metadata:** strip Matroska language suffix from tag keys ([#63](https://github.com/whoiskevinrich/holodex/issues/63)) ([#64](https://github.com/whoiskevinrich/holodex/issues/64)) ([30e570d](https://github.com/whoiskevinrich/holodex/commit/30e570da7bc68da59a79b054e14ea449e3c1051c))

## [1.3.0](https://github.com/whoiskevinrich/holodex/compare/v1.2.0...v1.3.0) (2026-06-29)


### 🚀 Features

* **enrich:** deduplicate enrichment photos by content hash (F34, ADR-050) ([#60](https://github.com/whoiskevinrich/holodex/issues/60)) ([5f6c3ea](https://github.com/whoiskevinrich/holodex/commit/5f6c3eac0fb86d23009290eb6c61448b33e8e2ad))
* **owner:** consolidate owner tooling into /owner hub + nav split (F35) ([#62](https://github.com/whoiskevinrich/holodex/issues/62)) ([d7faf61](https://github.com/whoiskevinrich/holodex/commit/d7faf6103a3ffdb6d8db7fb2119e49c1f9989314))

## [1.2.0](https://github.com/whoiskevinrich/holodex/compare/v1.1.0...v1.2.0) (2026-06-29)


### 🚀 Features

* **enrich:** don't overwrite owner-set person images on enrichment (F33, ADR-049) ([#57](https://github.com/whoiskevinrich/holodex/issues/57)) ([35b03bd](https://github.com/whoiskevinrich/holodex/commit/35b03bd3658c05130e53291d0cb6f9cffbd7ffcb))


### 📚 Documentation

* ADR-049 (+ index) and people-images spec F25.31 addendum. ([35b03bd](https://github.com/whoiskevinrich/holodex/commit/35b03bd3658c05130e53291d0cb6f9cffbd7ffcb))

## [1.1.0](https://github.com/whoiskevinrich/holodex/compare/v1.0.0...v1.1.0) (2026-06-29)


### 🚀 Features

* **admin-mode:** Admin Mode toggle to hide owner UI for visitor view (F29) ([#54](https://github.com/whoiskevinrich/holodex/issues/54)) ([e18ddd1](https://github.com/whoiskevinrich/holodex/commit/e18ddd1799fd8a94ca4556297831baba82798809))
* **metadata:** granular curation & merge + durable write queue (F30, ADR-048) ([#55](https://github.com/whoiskevinrich/holodex/issues/55)) ([bae434c](https://github.com/whoiskevinrich/holodex/commit/bae434c3d378aecc142c62a9efbc30ee4176bd15))
* **refresh:** per-item Refresh Metadata — forced re-extract + re-enrich (F31) ([#56](https://github.com/whoiskevinrich/holodex/issues/56)) ([7a5c03c](https://github.com/whoiskevinrich/holodex/commit/7a5c03c0648a986bfd2a4ba2f320eeaba232be86))


### ⚙️ CI / Build

* stop caching binfmt image to silence cache-reserve warning ([#52](https://github.com/whoiskevinrich/holodex/issues/52)) ([541ed4e](https://github.com/whoiskevinrich/holodex/commit/541ed4e0c52c0934c339b31f284805ff20ccabfd))

## 1.0.0 (2026-06-28)


### 🚀 Features

* **activity:** /status page + header indicator UI (F21.4-6) ([e1a9581](https://github.com/whoiskevinrich/holodex/commit/e1a95819f9ea2756bfa83b4b633de57ff0db604d))
* **activity:** backend read-model + 30-day job history (F21.1-3, ADR-028) ([1882a89](https://github.com/whoiskevinrich/holodex/commit/1882a8953b81640532d2daeedc26407c2854ea1d))
* **activity:** owner gating seam — ADMIN_TOKEN + requireOwner (F21.7, ADR-030) ([e7495f8](https://github.com/whoiskevinrich/holodex/commit/e7495f8e65c0d297999a04e12f8d74d89164d2fc))
* **api:** admin rescan endpoint + Prometheus /metrics (F13) ([6a40aea](https://github.com/whoiskevinrich/holodex/commit/6a40aeae52642e23b64c25478d7d52163832281d))
* **auth:** persist owner session across reloads via HttpOnly cookie (ADR-045) ([#51](https://github.com/whoiskevinrich/holodex/issues/51)) ([8efa124](https://github.com/whoiskevinrich/holodex/commit/8efa124e95b918b46fc086cad7f6fa7136b76122))
* **browse:** Phase 2 browse polish — sort, codecs, shelf, keyboard, responsive (F12) ([164e4b2](https://github.com/whoiskevinrich/holodex/commit/164e4b24e13cdc0a36cf5455becfe576e175a511))
* **config:** load a local .env for development config (ADR-027) ([0352e4c](https://github.com/whoiskevinrich/holodex/commit/0352e4cd67d273e0636977c6e57c640e727cdd77))
* **config:** load a local .env for development config (ADR-027) ([96f469d](https://github.com/whoiskevinrich/holodex/commit/96f469dc5cdb409f104e6bd870e170bb9f7e15be))
* **demo:** seeded showcase corpus generator ([dbda0d5](https://github.com/whoiskevinrich/holodex/commit/dbda0d5fd43499e3d17c5b88524fda6768d84809))
* **dist:** publish GHCR image + pull-based compose for self-hosting ([5d4554f](https://github.com/whoiskevinrich/holodex/commit/5d4554fcf819520dbd106b04e2d157e52d3ba8de))
* **dist:** publish GHCR image + pull-based compose for self-hosting ([8b83d2f](https://github.com/whoiskevinrich/holodex/commit/8b83d2f75795fcaa03c77540f1180dc5a9f5749e))
* **enrich:** metadata source plugins — People enrichment (F22, ADR-033) ([ddb6c1c](https://github.com/whoiskevinrich/holodex/commit/ddb6c1c86fd006b91290f5919d19a06798deb18c))
* **enrich:** metadata source plugins — People enrichment slice (F22, ADR-033) ([90b3b4a](https://github.com/whoiskevinrich/holodex/commit/90b3b4a0cbea2eb4eccfd71b91423d52d4519239))
* **enrich:** record enrich runs in activity history (F22.6b) ([2b568fc](https://github.com/whoiskevinrich/holodex/commit/2b568fc07c699ca4672e5a6cc2c94053210a9a53))
* **enrich:** render Website URLs as clickable new-tab links ([#41](https://github.com/whoiskevinrich/holodex/issues/41)) ([34a5bb7](https://github.com/whoiskevinrich/holodex/commit/34a5bb7bd51e9bb2e4439f2889374c7eec81a196))
* **enrich:** video enrichment (F26) + unified resolver (F27) + metadata writeback (F28) ([#35](https://github.com/whoiskevinrich/holodex/issues/35)) ([66d2a04](https://github.com/whoiskevinrich/holodex/commit/66d2a04ac3b2a21850e2893a6dab35acb5fa8e86))
* **mcp:** MCP server with 4 tools over stdio + HTTP/SSE (F10) ([77ae090](https://github.com/whoiskevinrich/holodex/commit/77ae090167bb937463fba2fb1a520321bc0d835a))
* **media:** soft-delete media with grace-period purge + Trash (F24) ([#34](https://github.com/whoiskevinrich/holodex/issues/34)) ([6d3cb98](https://github.com/whoiskevinrich/holodex/commit/6d3cb986f738f4548cbcb7b0dbec0cc5863bea27))
* **metadata:** configurable metadata field mapping (F20) ([4267654](https://github.com/whoiskevinrich/holodex/commit/4267654ef924d869f26b3d422f4df3903feb5fc0))
* **people:** A–Z jump-nav on people list + Tags-above-People on video page ([9d014e1](https://github.com/whoiskevinrich/holodex/commit/9d014e16603ba41ed439c9bf9803af5673e9c11f))
* **people:** crop editor mouse-wheel zoom + WYSIWYG crop fidelity (F25.15) ([aede191](https://github.com/whoiskevinrich/holodex/commit/aede191d428a196dfa7b24c1169a6ef9a51bd6ab))
* **people:** person aliases & merge (F23) ([88fba41](https://github.com/whoiskevinrich/holodex/commit/88fba4114ce176228eadcdbf6f6da41f1b423b08))
* **people:** person aliases & merge (F23) ([07df521](https://github.com/whoiskevinrich/holodex/commit/07df5212faaa51c42022e270b62e3eed532b772b))
* **people:** person images with themed placeholders (F24) ([c7f1f45](https://github.com/whoiskevinrich/holodex/commit/c7f1f45db31d209824e3477cde61725b94902fc1))
* **people:** person images with themed placeholders (F25) ([8d29713](https://github.com/whoiskevinrich/holodex/commit/8d29713ec1ec862c0b0d9f1a9ced3801b645b5f1))
* **people:** rule-of-thirds guide overlay in the crop editor ([c6f28c8](https://github.com/whoiskevinrich/holodex/commit/c6f28c8b41308400c1a199cc3909c21795b6b22e))
* **person-images:** person-page polish + gallery-cap hardening (F25.23-28) ([#44](https://github.com/whoiskevinrich/holodex/issues/44)) ([5e6a72a](https://github.com/whoiskevinrich/holodex/commit/5e6a72a76585a6275e4d7d36e7d3713f2cd821ae))
* **person-images:** show banner only when set (F25.30) ([#47](https://github.com/whoiskevinrich/holodex/issues/47)) ([e8818c8](https://github.com/whoiskevinrich/holodex/commit/e8818c8c341f599f9167bdd836678ea2c34cb055))
* Phase 1 MVP — indexer, browse/search UI, and 3-skin theming ([36e8bd8](https://github.com/whoiskevinrich/holodex/commit/36e8bd8f24a56a7d5544d20819158db190bd46b0))
* **quick-wins:** overlay fix, search history, fluid Back, "More with…" shelves ([5b1a83d](https://github.com/whoiskevinrich/holodex/commit/5b1a83dc50de5b80c867312f39ad00be2ac4dfcb))
* **quick-wins:** overlay fix, search history, fluid Back, "More with…" shelves ([296dbe1](https://github.com/whoiskevinrich/holodex/commit/296dbe1b1d830a01c1ed1b9ce69a554482c92392))
* **site:** interactive landing page with live skin-switcher ([4f0151b](https://github.com/whoiskevinrich/holodex/commit/4f0151be567384aba06008a6e6a4ea48b32331a8))
* **sort:** sticky per-page sort + seeded Random (ADR-045) ([#48](https://github.com/whoiskevinrich/holodex/issues/48)) ([f483a0b](https://github.com/whoiskevinrich/holodex/commit/f483a0b94c49dad08f1b5a198372af174366b844))
* System Activity — under-the-hood view (F21) ([6475b5a](https://github.com/whoiskevinrich/holodex/commit/6475b5a937452c63af486816d9fdf02be1818f8e))
* **thumbnails:** tiered cover-art pipeline (ADR-009) ([eab49dc](https://github.com/whoiskevinrich/holodex/commit/eab49dcd206683d36b86ccdea43808f9b0ed5f5d))
* **thumbnails:** tiered cover-art pipeline (ADR-009) ([59798d1](https://github.com/whoiskevinrich/holodex/commit/59798d1bfb5257db7da188fa36799b19aca5629e))


### 🐛 Bug Fixes

* **deps:** bump go-chi/chi to v5.3.0 (GHSA-vrw8-fxc6-2r93) ([3a9b387](https://github.com/whoiskevinrich/holodex/commit/3a9b387d5d97b6da7d13a67852146cc3bb2d9cf5))
* **deps:** bump go-chi/chi to v5.3.0 (GHSA-vrw8-fxc6-2r93) ([9c34727](https://github.com/whoiskevinrich/holodex/commit/9c3472790585e178b870d697c2999db04bd27023))
* **enrich:** auto-search picker on open; landing count + Recently-Added toggle ([728da0a](https://github.com/whoiskevinrich/holodex/commit/728da0a2f0b5f9e7bbbb3f1f47e8fa2bbfd431cd))
* **enrich:** picker focus trap + clearer highlight; slow-stub for QA 3.18/3.21 ([0ff7fde](https://github.com/whoiskevinrich/holodex/commit/0ff7fde608dce96bf04d63e8239ce4453d82a756))
* **enrich:** Tab reaches picker results (roving tabindex) ([d4a2d72](https://github.com/whoiskevinrich/holodex/commit/d4a2d728058d352da49f07608170e43eff1f75fe))
* **env:** restore HOLODEX_MEDIA_PATH in .env.example ([dffb63a](https://github.com/whoiskevinrich/holodex/commit/dffb63aa7a7bb14d36dbb2ef0ff122c934564cd9))
* **people:** F25 post-merge QA + review fixes ([35198ce](https://github.com/whoiskevinrich/holodex/commit/35198cecd1731fe8b1801ed167c886548f132ee0))
* **people:** global search returns a matched person's media (F23) ([fa8e352](https://github.com/whoiskevinrich/holodex/commit/fa8e352844eb9dca20751ad06c0fce7de09b5ce0))
* **people:** person-page image QA — hero band, gallery row, crop preview ([8ec68ca](https://github.com/whoiskevinrich/holodex/commit/8ec68ca89620dea91c86b79229b02e92592966ed))
* **people:** PR-review fixes — banner crop aspect, gallery loading, error handling ([a941c53](https://github.com/whoiskevinrich/holodex/commit/a941c5303c4e288d018a4c5f5584487f8e487d62))
* **person-images:** scale cropped banner correctly (5:2 not 5:1) ([#49](https://github.com/whoiskevinrich/holodex/issues/49)) ([5fbb6c2](https://github.com/whoiskevinrich/holodex/commit/5fbb6c205c2bbc937d546dd08feaab7f7a26dadd))
* **quick-wins:** guard async effects + reset playback/highlight on item change ([4868499](https://github.com/whoiskevinrich/holodex/commit/48684995e853ae8676097a96bd7c7b43fe237502))
* **scanner:** reactivate unchanged rows + guard zero-file walks ([#26](https://github.com/whoiskevinrich/holodex/issues/26)) ([fa51970](https://github.com/whoiskevinrich/holodex/commit/fa519707ab161fe375689419ecbf44c6e152af33))
* **scanner:** reactivate unchanged rows + guard zero-file walks ([#26](https://github.com/whoiskevinrich/holodex/issues/26)) ([48a6df9](https://github.com/whoiskevinrich/holodex/commit/48a6df900b8711207c0614b4bc101fef1a85cf4b))
* **security:** pass absolute paths to exiftool/ffprobe (argv flag-smuggling hardening) ([1c8b51b](https://github.com/whoiskevinrich/holodex/commit/1c8b51bdfa666ebe5aff0513b3ef8744ed312cb3))
* **thumbnails+enrich:** cover-art detection, thumbnail cache-busting, F26-F28 follow-ups ([#40](https://github.com/whoiskevinrich/holodex/issues/40)) ([ff22255](https://github.com/whoiskevinrich/holodex/commit/ff222554594c6fb1683ffc83889f52d9bff0fa90))
* **web:** read recorded year in UTC to fix off-by-one ([25ae8b5](https://github.com/whoiskevinrich/holodex/commit/25ae8b567ab47217115c42cefb71122e07cb7c4a))


### 🚜 Refactor

* **activity:** simplify the gating seam (/simplify) ([0129a34](https://github.com/whoiskevinrich/holodex/commit/0129a34564d35083f04a5b6238cdab686078786f))
* **enrich:** /simplify follow-ups ([5e55eb2](https://github.com/whoiskevinrich/holodex/commit/5e55eb2c576cc25d508291080c59d2b4b35c5e03))


### 📚 Documentation

* add .showcase.md self-report for portfolio sync ([92b344d](https://github.com/whoiskevinrich/holodex/commit/92b344dd2687cb6d767cb20314b5f60091af4f35))
* add .showcase.md self-report for portfolio sync ([a3febfd](https://github.com/whoiskevinrich/holodex/commit/a3febfdad3e28a3d15fc28e4668706e076663138))
* add provider hand-off specs (generic contract + TMDB worked example) ([b245bb2](https://github.com/whoiskevinrich/holodex/commit/b245bb2c888f48c9023b1dee7aef0e7ca7d8e400))
* ADR-020 (frontend embed/build, supersedes ADR-007 mechanics), ADR-021 (theming tokens), ADR-022 (defer in-process cache); phase-1 spec + testing-strategy marked implemented; CLAUDE.md gains token-only styling discipline + 3-skin QA rules. ([36e8bd8](https://github.com/whoiskevinrich/holodex/commit/36e8bd8f24a56a7d5544d20819158db190bd46b0))
* **adr-020:** note MEDIA_PATH unification (amends the HOLODEX_MEDIA_PATH reference) ([71edff1](https://github.com/whoiskevinrich/holodex/commit/71edff1f5f70714c6997b4a0ed3d02f6cd0a6bb0))
* **adr-025:** note the v4 space-y/x selector change ([8f5173a](https://github.com/whoiskevinrich/holodex/commit/8f5173a6b1dd0a657ccf16771b31655ebc59e79e))
* bump ADR count to 34 after ADR-035 merge ([5188044](https://github.com/whoiskevinrich/holodex/commit/5188044901cc3a3c184af9d301354824628dd232))
* **enrich:** ADR-039 provider asset URLs + asset_hosts allowlist ([#32](https://github.com/whoiskevinrich/holodex/issues/32)) ([f6c5880](https://github.com/whoiskevinrich/holodex/commit/f6c588054669d0d76d6eb2fcb49d166b8e089eaa))
* **enrich:** explicit file placement in F22 QA checklist ([9747fda](https://github.com/whoiskevinrich/holodex/commit/9747fda82005e5f93954db787762f48772ad5120))
* **enrich:** group QA checklist by verifier (Setup/Smoke/Agent/Human) ([e700db7](https://github.com/whoiskevinrich/holodex/commit/e700db7526625f6aecae37bfe715862ff3b95f07))
* **enrich:** mark QA 3.12 done (enrich job history) ([07cfcd4](https://github.com/whoiskevinrich/holodex/commit/07cfcd4c3390cc165475d43da7557acc3e11c9db))
* **enrich:** number QA-checklist items (section.item) for quick feedback ([d203970](https://github.com/whoiskevinrich/holodex/commit/d2039708b8a9a725eff3aa739be15b714087809d))
* **enrich:** tag QA items by verifier (smoke/agent/human) ([196281f](https://github.com/whoiskevinrich/holodex/commit/196281f5b83bd5858c0fb8d4096e9f6bd32a8e1d))
* **F21:** design handoff for /status page + header indicator ([7b113ff](https://github.com/whoiskevinrich/holodex/commit/7b113ff19337f22576e41e52684c1780eb080a54))
* **F21:** spec System Activity "Under the Hood" + ADR-028/030 + tests ([afe8bce](https://github.com/whoiskevinrich/holodex/commit/afe8bcefdbf39cb24d813b1edea2c2dd2645baca))
* **governance:** task-tracking rules + ignore personal productivity files ([112cfb3](https://github.com/whoiskevinrich/holodex/commit/112cfb3b6de6b8e4769d07ae13942de057d73112))
* **governance:** track tasks in the main worktree TASKS.md ([5dcc539](https://github.com/whoiskevinrich/holodex/commit/5dcc5394efb8c90e15c34a68764f8ad156d6c55d))
* provider hand-off specs (generic contract + TMDB worked example) ([271911d](https://github.com/whoiskevinrich/holodex/commit/271911d2c5b7779a2c33441c512689b75bf8a9c2))
* **quick-wins:** add QA checklist ([6695f1e](https://github.com/whoiskevinrich/holodex/commit/6695f1e7ef3a1463bb545c03ef28a81ccceddfbb))
* **readme:** product-first rewrite with three-skin gallery ([f6238ca](https://github.com/whoiskevinrich/holodex/commit/f6238ca0aafbfc244569f8c2a118d86b01b4e7c2))
* refresh feature highlights for shipped Phase 2 + F22 enrichment ([cc38f11](https://github.com/whoiskevinrich/holodex/commit/cc38f11012ef19f1e4fc845e94e78c6610f43a8a))
* refresh feature highlights for shipped Phase 2 + F22 enrichment ([e7dbc36](https://github.com/whoiskevinrich/holodex/commit/e7dbc360fba47e71abc64f51a15e5bff3ceda24f))
* refresh README + flesh out metadata-sources.yaml.example ([21f8652](https://github.com/whoiskevinrich/holodex/commit/21f8652f1d4f4793c62b6f1d1f160d5a2c451392))


### 🧪 Testing

* **enrich:** bundle a runnable fake provider stub for manual QA ([77e2212](https://github.com/whoiskevinrich/holodex/commit/77e2212137eb6b55f18f5477ffd38db8c97b1d8c))
* **people:** cover the asset sink (normalize + rollback) and upload size-cap ([86f40cc](https://github.com/whoiskevinrich/holodex/commit/86f40cc6732edde77d67594cf98bb10a9d9e9cb8))


### ⚙️ CI / Build

* **codeql:** fix init input name (language -&gt; languages) ([c638eac](https://github.com/whoiskevinrich/holodex/commit/c638eaccc4287843a180a145324e1bcbbbc77788))
* **codeql:** use manual go build instead of autobuild ([80948af](https://github.com/whoiskevinrich/holodex/commit/80948af59e7eb081c14c52e7262e9726f24519e1))
* **image:** fix Trivy action tag (0.36.0 -&gt; v0.36.0) ([8c30d73](https://github.com/whoiskevinrich/holodex/commit/8c30d73c362520833faa52320f67c5a0e671c5d5))
* **image:** fix Trivy action tag (0.36.0 → v0.36.0) ([8887798](https://github.com/whoiskevinrich/holodex/commit/88877989cc56d79fe377a04a025395b28f547e6d))
* **pages:** deploy landing page to GitHub Pages at holodex.whoiskevinrich.com ([ae378f8](https://github.com/whoiskevinrich/holodex/commit/ae378f8e5c5d814122369e9f2a4d5715f516a723))
* PR quality gate, supply-chain scanning, and tag-driven releases ([c7fe52a](https://github.com/whoiskevinrich/holodex/commit/c7fe52abc48936c24f5ccc12aaff7388553ffb3a))
* PR quality gate, supply-chain scanning, and tag-driven releases ([8775e9c](https://github.com/whoiskevinrich/holodex/commit/8775e9cfc1ae39c3967c81e9bb5070f5b4751f2e))
* **release:** automate version computation with Release Please (ADR-043) ([#45](https://github.com/whoiskevinrich/holodex/issues/45)) ([1d82c59](https://github.com/whoiskevinrich/holodex/commit/1d82c5973a72ab7e15d91c53e7563b7edacd725f))
* **release:** bump release-please-action to v5 (node24) ([#50](https://github.com/whoiskevinrich/holodex/issues/50)) ([113258a](https://github.com/whoiskevinrich/holodex/commit/113258a113e3bc371a4317169346ccd3fa2813c9))
* **release:** git-cliff changelog + GHCR deployment linkage (ADR-034) ([4be79ab](https://github.com/whoiskevinrich/holodex/commit/4be79ab7b4bd8530c88e19269611d0ebbe22220f))
* **release:** git-cliff changelog + GHCR deployment linkage (ADR-034) ([61559e1](https://github.com/whoiskevinrich/holodex/commit/61559e1bda8a4e9f37189518ab84477095b59044))
* scope image build to source paths, gate release on CI, add CodeQL concurrency (ADR-035) ([f1ab4dd](https://github.com/whoiskevinrich/holodex/commit/f1ab4dd76a5e4ccbfd657939db886ff6f2394511))
* scope image build, gate release on CI, add CodeQL concurrency (ADR-035) ([0703e1a](https://github.com/whoiskevinrich/holodex/commit/0703e1a31b148c37b8897e27613689f4591ceac1))
* **web:** migrate Tailwind CSS v3 → v4 (CSS-first config) ([d3c80c8](https://github.com/whoiskevinrich/holodex/commit/d3c80c8a6f7f17486f419971ac756aa80bbe7529))
* **web:** migrate Tailwind CSS v3 → v4 (CSS-first config) ([5acb50f](https://github.com/whoiskevinrich/holodex/commit/5acb50fcb5c52a555a8c27b3c678b4548ce955d6))
* **windows:** embed asInvoker manifest to suppress UAC prompt on launch ([#39](https://github.com/whoiskevinrich/holodex/issues/39)) ([8599a80](https://github.com/whoiskevinrich/holodex/commit/8599a8011fe93dd2bd1eeb12729f6400b28441f2))
