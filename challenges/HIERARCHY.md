# Challenges hierarchy

Generated listing of the real tree under `challenges/`. Topic is outermost and
its `NN` is the learning-path order; **level** (junior · middle · senior ·
staff) is the innermost dir, directly above each puzzle.

```
challenges/<NN-topic>/[<MM-subtopic>/]<level>/<puzzle>/
```

- A topic either splits into `MM-subtopic` dirs or holds the four level dirs
  directly. Both shapes appear below.
- Unauthored slots hold a `.keep`.
- Regenerate with `bash scripts/hierarchy-skeleton.sh` — this file is output,
  never hand-edited.
- Structure spec: [PLAN.md](PLAN.md). Authoring law: [GENERATION.md](GENERATION.md).

**Topics:** 8.

---

## 01-language-basics
*450 puzzles · subtopic shape*

### 01-variables-and-constants
- **junior** (10)
  `byteunits`, `discard`, `endpoint`, `plan-limits`, `retries`, `shadow`, `swap`, `temperature`, `typedconst`, `zerovalues`
- **middle** (10)
  `byte-shift`, `clamp`, `frame-budget`, `int-limits`, `iota-perms`, `pi-precision`, `revoke`, `score-tiers`, `temp-scale`, `weekday-iota`
- **senior** (10)
  `iota-offset`, `kb-shift`, `maxint-signbit`, `percent-order`, `revoke-xor`, `rgb-pack`, `status-zero`, `sum-shadow`, `tier-threshold`, `uint-underflow`
- **staff** (10)
  `abs-minint`, `fixed-cents`, `float32-precision`, `hex-byte`, `iota-reset`, `kib-scale`, `minint-shift`, `overflow-mul`, `signbit-mask`, `untyped-ratio`

### 02-data-types
- **junior** (20)
  `almostequal`, `average`, `bytecat`, `c2f`, `checksum`, `clockmod`, `complexabs`, `escapes`, `evenodd`, `firstrune`, `hexdigit`, `majority`, `nancheck`, `narrowing`, `quote`, `rawpath`, `round2`, `runecount`, `truncate`, `vowelcount`
- **middle** (20)
  `atoi`, `baseconv`, `caesar`, `clamp01`, `csvfield`, `epsiloneq`, `gcd`, `hexencode`, `itoa`, `lerp`, `luhn`, `moneyparse`, `parsehex`, `popcount`, `reverserunes`, `rotate`, `semverparse`, `slugify`, `titlecase`, `utf8truncate`
- **senior** (18)
  `clampbyte`, `countwords`, `csvsplit`, `durationparse`, `fletcher16`, `hexdecode`, `ipv4parse`, `jsonescape`, `maskcard`, `normspaces`, `ordinal`, `padleft`, `parsebool`, `runeat`, `runewidth`, `splitlines`, `tolowerascii`, `wordwrap`
- **staff** (12)
  `bankround`, `base64val`, `checkedadd`, `endianswap`, `floatbits`, `fnv1a`, `graycode`, `parity`, `rune2decode`, `utf8count`, `utf8valid`, `varint`

### 03-composite-types
- **junior** (28)
  `arrayval`, `checkoutgrid`, `concat`, `contains`, `copyslice`, `counter`, `dedupe`, `filterpos`, `flatten`, `getdefault`, `gradebook`, `invert`, `keys`, `lastn`, `lookup`, `mapmerge`, `minmax`, `point`, `rectarea`, `removeindex`, `reverse`, `rowsum`, `structsum`, `structupdate`, `subslice`, `sumints`, `uniquecount`, `wordfreq`
- **middle** (28)
  `anagramgroup`, `chunk`, `dedupesorted`, `groupby`, `groupstructs`, `histogram`, `insertat`, `joinmanual`, `matmul`, `mergesorted`, `mostcommon`, `movezeros`, `partition`, `reverseinplace`, `rotate`, `runlength`, `setdiff`, `setintersect`, `setunion`, `sortstructs`, `splitmanual`, `structfilter`, `takewhile`, `topk`, `transpose`, `twosum`, `window`, `zip`
- **senior** (26)
  `appendcapshared`, `appendnotcaptured`, `arrayvalue`, `commaokzero`, `copyemptydst`, `deduporder`, `embeddingshadow`, `emptystructset`, `filterreuse`, `grid2dalias`, `jsontag`, `mapstructupdate`, `mergedirection`, `nestedmapinit`, `nilmap`, `nilvsempty`, `preallocindex`, `rangecopymutate`, `removeorder`, `shallowclone`, `sliceequal`, `sortmutates`, `stackpop`, `subsliceclamp`, `twodshallow`, `valuereceiver`
- **staff** (18)
  `appendnilreturn`, `appendtwobranch`, `bufconcat`, `clipcap`, `copyshiftleft`, `gridcolsum`, `growthstale`, `insertshift`, `keyfromstruct`, `maparraykey`, `mapclonesharedslice`, `mapniljson`, `ringbuffer`, `rotate90`, `sliceleak`, `slicetoarray`, `stringimmutable`, `structpadding`

### 04-functions
- **junior** (30)
  `absif`, `averagef`, `cascade`, `clampf`, `clamploop`, `countdown`, `countword`, `dayname`, `divmod`, `doublecopy`, `firstlast`, `fizzbuzz`, `gcdloop`, `grade`, `gradeif`, `gridsum`, `ifinit`, `joinv`, `leapyear`, `max3`, `minmax`, `nocopysliceval`, `reverseloop`, `signswitch`, `sumrange`, `sumv`, `swap2`, `tagless`, `tally`, `weekday`
- **middle** (30)
  `adder`, `appendall`, `bumpptr`, `compose`, `counter`, `curry`, `deferbump`, `deferloop`, `deferorder`, `defersnapshot`, `dropwhile`, `fallthru`, `filterints`, `firstpair`, `flatten`, `gotoretry`, `groupby`, `mapints`, `maxvar`, `memoize`, `namedret`, `oncefn`, `perindex`, `pipeline`, `reduceints`, `repeatfn`, `safecall`, `takewhile`, `tracker`, `zipwith`
- **senior** (30)
  `aliasbug`, `allpositive`, `appendclobber`, `appendignored`, `bsearchbug`, `classifybug`, `cleanupcount`, `copyshort`, `counternilmap`, `deferargbug`, `deferwipe`, `deletebug`, `factbug`, `handlerbug`, `insertbug`, `nestedmap`, `oddbug`, `pairbug`, `prefixbug`, `rangemutate`, `recoverdirect`, `reversebug`, `runecount`, `shadowerr`, `skipbug`, `spreadmissing`, `stalecap`, `thresholdbug`, `tierbug`, `windowmax`
- **staff** (30)
  `accreset`, `appendwhilerange`, `bareoverwrite`, `bytesum`, `capretain`, `commaok`, `compactcopy`, `deferbeforeacq`, `deferslicearg`, `elemptr`, `iifeinit`, `labeledcont`, `maskpanic`, `methodval`, `nilappend`, `nilcallback`, `prealloc`, `recoverlost`, `recovertype`, `repanic`, `reusedbuffer`, `rotate3`, `runeindex`, `sharedcell`, `shortcircuit`, `stackpush`, `switchinit`, `tracescope`, `twoappend`, `wraperr`

### 05-pointers
- **junior** (30)
  `addvia`, `applyptr`, `bumpfield`, `clampptr`, `clearref`, `copyval`, `countnil`, `deposit`, `doubleidx`, `fillptr`, `incptr`, `isempty`, `listlen`, `mapbump`, `maxptr`, `negate`, `newint`, `orzero`, `pushslice`, `reseat`, `resetnode`, `samecart`, `sameptr`, `scaleall`, `setzero`, `sumptrs`, `swapcounts`, `swapptr`, `toggle`, `valueor`
- **middle** (30)
  `appendtail`, `boundmethod`, `bstcontains`, `bstinsert`, `bucketadd`, `concatlist`, `copylist`, `counterinc`, `countif`, `countleaves`, `deduplist`, `dellist`, `elemptrs`, `hascycle`, `listslice`, `makeuser`, `mergelists`, `midnode`, `mirrortree`, `nthfromend`, `ptrstack`, `pushfront`, `revlist`, `rotatelist`, `setfield`, `sumlist`, `sumtree`, `swappairs`, `treeheight`, `vscale`
- **senior** (30)
  `applyinplace`, `clonesharetail`, `cyclenoguard`, `dblappend`, `delhead`, `derefearly`, `elemstale`, `eqconfuse`, `hoistedaddr`, `insertnoreattach`, `insertoverwrite`, `lenoffbyone`, `mapptrupdate`, `mergelost`, `methodcopy`, `minseed`, `nestptr`, `nthoff`, `popnoguard`, `pushnoassign`, `removeatlist`, `reseatlocal`, `reverselose`, `revreturnhead`, `shallowclone`, `shallowcopy`, `sumtreebug`, `swapwrong`, `tailnoupdate`, `valuerecv`
- **staff** (30)
  `alignof`, `arraysharing`, `arrtoslice`, `clearptrs`, `deepptrfield`, `escapereturn`, `escapeslice`, `fieldoffset`, `floatbits`, `mapdelnil`, `mapstructptr`, `methodexpr`, `nilslicedata`, `nilunsafe`, `offsetpad`, `poolreset`, `ptrfieldsize`, `retainbacking`, `shrinkretain`, `sizeofarray`, `sizeofptr`, `sizeorder`, `slicedata`, `strbytes`, `stringbyte`, `structasarray`, `structconv`, `unsafeslice`, `unsafestride`, `widthmismatch`

## 02-methods-and-interfaces
*240 puzzles · subtopic shape*

### 01-methods
- **junior** (30)
  `absval`, `addcalc`, `area`, `average`, `celsius`, `deposit`, `describe`, `distance`, `doubled`, `fullname`, `greet`, `increment`, `isadult`, `isempty`, `iseven`, `listlen`, `maxval`, `minval`, `negate`, `peek`, `perimeter`, `popstk`, `pushstk`, `resetctr`, `scale`, `statssum`, `toggle`, `translate`, `upper`, `withdraw`
- **middle** (30)
  `applyfn`, `applyslice`, `buildstr`, `chainptr`, `closurectr`, `compareto`, `decoder`, `deepclone`, `embedcount`, `encoder`, `filterslice`, `fmtstringer`, `httpmethod`, `iterator`, `jsonmarshal`, `jsonunmarshal`, `makeadder`, `mapslice`, `mergeobj`, `methodexpr`, `methodval`, `multicheck`, `multiembed`, `override`, `pipebuild`, `promote`, `reduceslice`, `sortby`, `treewalk`, `withopt`
- **senior** (30)
  `adapterpatt`, `asyncfetch`, `backoff`, `builderpatt`, `chainresp`, `circuitbreak`, `commandpatt`, `compositepatt`, `decorator`, `eventbus`, `facadepatt`, `factorymeth`, `flyweightpatt`, `iterpatt`, `lazyinit`, `mementopatt`, `memorize`, `middleware`, `observer`, `onceinit`, `poolworker`, `proxyobj`, `pubsub`, `ratelimit`, `retrylogic`, `statepattern`, `strategypatt`, `templatemeth`, `timerreset`, `visitorpatt`
- **staff** (30)
  `actorpatt`, `actorrouter`, `arcpool`, `astrewriter`, `astvisitor`, `bloomfilter`, `concurmap`, `countmin`, `epollwrap`, `exprparser`, `fluxpattern`, `gcmark`, `gcswp`, `hazardptr`, `hyperlogl`, `io_uring`, `jitsim`, `lockfreestk`, `lrumemcache`, `mmapfile`, `promisefut`, `raftnode`, `reactivepatt`, `readcopyp`, `ringbuffer`, `rwlockopt`, `shardedmap`, `stmtransact`, `syncpool`, `vmopcode`

### 02-interfaces
- **junior** (30)
  `animalsay`, `authcheck`, `cloner`, `closerifc`, `compareifc`, `counter`, `describer`, `eater`, `enumerifc`, `erriface`, `flyer`, `formatter`, `logger`, `marshaler`, `notifier`, `payment`, `readerifc`, `resetter`, `sayhello`, `shapearea`, `shapeperi`, `sortiface`, `speaker`, `storage`, `stringer`, `swimmer`, `toggler`, `unmarshaler`, `validator`, `writerifc`
- **middle** (30)
  `anyvalue`, `assertsafe`, `cachelayer`, `comparator`, `decorator`, `erroras`, `errorsis`, `fmtstring`, `funcadapt`, `groupby`, `ifacecomp`, `ifaceembed`, `ifacemap`, `ifaceslice`, `iowriter`, `marshalreg`, `mergesort`, `methodset`, `middleware`, `niliface`, `nullobject`, `pluginreg`, `retryifc`, `roundtrip`, `sortslice`, `statemach`, `streamfilt`, `typeassert`, `typeswitch`, `visitorifc`
- **senior** (30)
  `allocbound`, `batchwriter`, `bloomifc`, `boundedcache`, `chunkreader`, `circuitifc`, `copyonwrite`, `ctxsource`, `deadlineifc`, `dedupstream`, `escapeaudit`, `histogram`, `iterchain`, `lazyload`, `lrucache`, `mergemany`, `observerbus`, `pipelinestg`, `poolencoder`, `ratelimitifc`, `refcount`, `ringsink`, `semaphoreifc`, `shardstore`, `singleflight`, `sinkfanout`, `streamagg`, `topkstream`, `workerpool`, `zerocopy`
- **staff** (30)
  `atomicbitset`, `atomicswap`, `atomicvsmutex`, `boundedq`, `chanselect`, `ctxtree`, `cyclicbarrier`, `epochreclaim`, `errgrouplite`, `falsesharing`, `fanin`, `finalizerq`, `goroutineleak`, `ifaceheader`, `itabcost`, `lockfreestk`, `memmodelpub`, `methodvalue`, `mpmcring`, `onceresult`, `panicunwind`, `parallelmap`, `rwlockopt`, `seqlockifc`, `sliceleak`, `spinlock`, `structlayout`, `typeswitchtab`, `unsafeslice`, `workstealq`

## 03-error-handling
*120 puzzles · flat shape*

- **junior** (30)
  `allnil`, `cfgget`, `checktemp`, `chunksize`, `counterrs`, `divide`, `elemat`, `errmsg`, `firsterr`, `firstfail`, `haserror`, `inrange`, `lasterr`, `lookupkey`, `modulo`, `mustfind`, `ordefault`, `orzero`, `parsepair`, `percent`, `popstack`, `positive`, `requiretext`, `retrytwice`, `sqrtneg`, `sumpositive`, `validage`, `validateall`, `validemail`, `withdraw`
- **middle** (30)
  `asinjoin`, `causeerr`, `chainmsgs`, `classify`, `errorlist`, `fielderrs`, `findsentinel`, `httpcode`, `indexwrap`, `isany`, `isnotfound`, `joinerrs`, `joinmsgs`, `joinsplit`, `mapwrap`, `mustatoi`, `parseerr`, `retryattempts`, `rootcause`, `runall`, `safeclose`, `stripwrap`, `temperr`, `unwrapone`, `validationerr`, `wrapall`, `wrapdepth`, `wraperr`, `wrapfunc`, `wrapnonnil`
- **senior** (30)
  `assertpanic`, `budgetsteps`, `circuitstate`, `dedupeerrs`, `deferorder`, `errcache`, `errclass`, `errcollector`, `errreport`, `firstsuccess`, `grouprules`, `mustatoipanic`, `mustvalue`, `namedresult`, `nilinterface`, `opaqueerr`, `panicerror`, `panicindefer`, `recoverdiv`, `recoverloop`, `retrypolicy`, `runsafe`, `safecall`, `sanitize`, `stackframes`, `tolerantparse`, `tracederr`, `twophase`, `withstack`, `wrapbudget`
- **staff** (30)
  `asall`, `asinterface`, `boundedjoin`, `chainto`, `consterr`, `customas`, `customis`, `dedupejoin`, `depthlimit`, `firstleaf`, `formatnest`, `formatverb`, `isprecedence`, `joinflatten`, `joinorder`, `leafsummary`, `matchfunc`, `multiwrap`, `nilsafejoin`, `noallocerr`, `panicstack`, `repanic`, `safeis`, `sentineltable`, `treedepth`, `treestring`, `unwrapboth`, `unwrapcycle`, `walkchain`, `wraponce`

## 04-generics
*200 puzzles · flat shape*

- **junior** (50)
  `absgen`, `aliasgen`, `assertequalhelper`, `avggen`, `boxgen`, `cachegen`, `chunkgen`, `clampgen`, `cmpcomparegen`, `comparegen`, `containsgen`, `filtergen`, `firstof`, `groupbygen`, `identityfn`, `indexofgen`, `inferenceexplicit`, `issortedgen`, `lastof`, `listgen`, `longesttext`, `mapfn`, `mapsclonegen`, `matrixgen`, `maxof`, `maxslice`, `minmaxbuiltin`, `minof`, `optionalgen`, `pairgen`, `queuegen`, `reducegen`, `reversegen`, `ringgen`, `setgen`, `slicesbinsearch`, `slicesclonegen`, `slicescompact`, `slicescontains`, `slicesmaxmin`, `slicessortfunc`, `sortedcopy`, `stackgen`, `sumifgen`, `sumnum`, `swapgen`, `tildeint`, `treegen`, `uniquegen`, `zipwithgen`
- **middle** (50)
  `bfsgen`, `comparableembed`, `composegen`, `currygen`, `divmodgen`, `eventbusgen`, `fieldaccessgen`, `flatmapgen`, `gcdgen`, `graphgen`, `heapgen`, `lessergen`, `lrugen`, `mapsdeletefunc`, `mediangen`, `memoizegen`, `mergesortedgen`, `methodtypeparamgen`, `minbygen`, `minstackgen`, `nansafegen`, `numberfull`, `orderedmapgen`, `percentilegen`, `powintgen`, `pqgen`, `preallocgen`, `queuetwostacks`, `rotategen`, `satadd`, `scangen`, `signedonly`, `slicesbsearchfunc`, `slicescompactfunc`, `slicesconcatstd`, `slicesdeletefunc`, `slicesgrowgen`, `slicesminmaxfunc`, `tabletestgen`, `takewhilegen`, `tempconv`, `topngen`, `transposegen`, `triegen`, `typeswitchgen`, `unionfindgen`, `uniquebygen`, `variancegen`, `windowgen`, `zipmapgen`
- **senior** (50)
  `aliasbug`, `bagzerobug`, `batcherbug`, `bfsmarkbug`, `binsearchbug`, `buildcapbug`, `chainmergebug`, `clipbug`, `compactbug`, `concatalias`, `deepclonebug`, `defaultmapzerobug`, `divbug`, `dropwhilebug`, `everynthzerobug`, `filterinplacebug`, `groupbybug`, `growbug`, `heapsiftbug`, `insertboundbug`, `interleaveremainderbug`, `lastindexbug`, `lazyzerobug`, `lrupromotebug`, `mapiterbug`, `memoizezerobug`, `mergetiebug`, `minstacksyncbug`, `nanbug`, `orderedmapdupbug`, `partitionorderbug`, `percentilebug`, `pqtiebug`, `queuetwostacksbug`, `ringstartbug`, `rotatebug`, `satbug`, `scanbug`, `seedbug`, `setopsmutatebug`, `stablebug`, `tiebug`, `topnstablebug`, `transposeraggedbug`, `triesetbug`, `unionfindbug`, `uniquekeybug`, `windowbug`, `windowmaxexpirebug`, `zipmapbug`
- **staff** (50)
  `anyboxhotloopbug`, `asserthelperpassbug`, `binheapchildbug`, `bucketsplitcopybug`, `clipheaderbug`, `clone2dsharebug`, `cmpoverflowbug`, `dequewrapmodbug`, `dsucompressbug`, `intervalboundbug`, `lesserselfbug`, `lowerboundbug`, `lruo1bug`, `memokeynormbug`, `multisetremovebug`, `mustswallowbug`, `nanminmaxbug`, `orderleakbug`, `ordmapunlinkbug`, `percentilerankbug`, `pipelinerebuildbug`, `prealloclenbug`, `prependquadbug`, `ptrmethodsetbug`, `radixlongestbug`, `rankvalueonlybug`, `retainbug`, `ringcapbug`, `satclampbug`, `scaleroundbug`, `shallowclonebug`, `sparsegridkeybug`, `stdbinsearchcmpbug`, `stdcompactadjbug`, `stdcomparelenbug`, `stddeletediscardbug`, `stdequalfuncfieldbug`, `stdinsertdriftbug`, `stdmapsclonealiasbug`, `stdmapsdeletewalkbug`, `stdrepeatsharedbug`, `stdsortstableweakbug`, `stringkeycollidebug`, `tablecaseptrbug`, `tallycopybug`, `tildeconvbug`, `typeswitchdefaultbug`, `unionprecisionbug`, `unsigneddeltabug`, `versionsnapaliasbug`

## 05-concurrency
*602 puzzles · subtopic shape*

### 01-goroutines
- **junior** (30)
  `aspectratio`, `backupuploader`, `cachewarmer`, `certchecker`, `csvexporter`, `diskreporter`, `dnsresolver`, `emailnormalizer`, `healthchecker`, `invoicerenderer`, `keygenerator`, `logshipper`, `metricsdashboard`, `pricefetcher`, `progressbar`, `ratelimiter`, `retryplanner`, `searchindexer`, `shardrouter`, `sitemapcrawler`, `slugifier`, `spamfilter`, `startupsequence`, `storagereporter`, `telemetryflusher`, `testsharder`, `thumbnailer`, `translationqueue`, `videotranscoder`, `weatherimporter`
- **middle** (30)
  `artifactgc`, `auditrollup`, `bitrateprobe`, `boundedcrawl`, `certrenewal`, `cishardrunner`, `cronfanout`, `dnspropagation`, `docindexer`, `fraudscanner`, `healthfanout`, `inventorysweep`, `invoiceguard`, `lagcheck`, `licenseaudit`, `linkharvest`, `logworkerpool`, `metricsbatcher`, `paymentsettle`, `queuereaper`, `receiptmailer`, `regionreplicator`, `shardbackup`, `shipmenttracker`, `sitemapfrontier`, `snapshotquorum`, `spamscorer`, `telemetryretry`, `thumbnailfarm`, `warmupgate`
- **senior** (30)
  `alertdispatcher`, `auditexporter`, `backupuploader`, `blobchecksummer`, `cachewarmer`, `certrenewer`, `cisharddispatch`, `configreloader`, `crawlerfrontier`, `flagsyncer`, `healthprobe`, `indexcompactor`, `invoicemailer`, `ledgerposter`, `licenseauditor`, `logshipflush`, `metricsrollup`, `playlistprefetcher`, `queuedrainer`, `receiptarchiver`, `regionpinger`, `replicaseeder`, `resolverpool`, `sitemapfetcher`, `spamscorer`, `tenantmigrator`, `thumbnailer`, `tracespooler`, `videotranscoder`, `webhookfanout`
- **staff** (30)
  `auditbuilder`, `batchbuffer`, `cachestampede`, `compactionmerger`, `crawlpool`, `deployfence`, `fanoutleak`, `fleetrollup`, `heartbeatpool`, `impressioncounter`, `indexappend`, `jobfanin`, `latencybuckets`, `metricflush`, `orderpanic`, `poolreuse`, `prefetchpipeline`, `queueclose`, `replicaprobe`, `retryswarm`, `sequenceissuer`, `sessionregistry`, `shardaggregator`, `shutdownbarrier`, `snapshotpublish`, `statusbroadcast`, `streamstopper`, `tokenbucket`, `traceflush`, `uploadsemaphore`

### 02-channels
- **junior** (30)
  `batchtotal`, `buildlog`, `bytecount`, `cachewarm`, `csvline`, `feepipeline`, `framereader`, `healthprobe`, `invoicetotal`, `latencypeak`, `logbatch`, `metricdrop`, `orderfeeds`, `ordership`, `pagefeed`, `previewfeed`, `queuedrain`, `queuepeek`, `resizeworker`, `scrapequeue`, `seatfilter`, `sensorlast`, `sensorpair`, `shardids`, `shardsplit`, `shardwarmup`, `statuscount`, `tagnorm`, `tempavg`, `thumbnailer`
- **middle** (30)
  `auditdrain`, `billingretry`, `buildlogtail`, `bulkupload`, `cachewarmer`, `chatfanout`, `checkoutsplitter`, `csvimporter`, `deviceheartbeat`, `firehosetee`, `idlewatchdog`, `ingestlimiter`, `inventoryreserve`, `ledgerreconcile`, `metricsflush`, `orderdedupe`, `ordermerge`, `partitionrouter`, `paymentworkers`, `presencesweeper`, `pricecoalesce`, `replicafirst`, `scrapecollect`, `sensorfailover`, `shipmentpipeline`, `stockreplenish`, `telemetrysampler`, `tokengate`, `tradeledger`, `webhookenqueue`
- **senior** (30)
  `auditbroadcast`, `batchreceiver`, `buildfanout`, `cachestampede`, `compactionmerge`, `connpool`, `deadletterdrain`, `eventbroadcast`, `exportcursor`, `failoverswitch`, `gracefulflush`, `healthpoller`, `jobdispatch`, `logshipper`, `metricsrollup`, `prioritydrain`, `queuebackpressure`, `quotameter`, `rebalancewatch`, `replicasync`, `searchhedge`, `sessiontimeout`, `shardcollector`, `snapshotreader`, `streamcancel`, `syncbridge`, `telemetrybatch`, `tenantrouter`, `uploadresume`, `webhookspill`
- **staff** (30)
  `batchflush`, `batchspool`, `controlstarve`, `crawlercancel`, `creditflow`, `dbtokenpool`, `dedupewindow`, `dropoldest`, `fanoutcancel`, `flushtail`, `hedgeabort`, `hotselect`, `ingestpause`, `ledgerstream`, `logtee`, `mergedrain`, `meterspill`, `pageorder`, `presencefanout`, `quotacollector`, `regionmerge`, `replywindow`, `reportcollect`, `rpcreply`, `shardworkers`, `sourceorder`, `spanbuffer`, `stageclose`, `streamretry`, `tickcollapse`

### 03-sync-and-atomics
- **junior** (30)
  `allowlist`, `auditlog`, `billingtotals`, `bufferpool`, `cachestats`, `circuitstate`, `configswap`, `connregistry`, `dbpoolinit`, `dedupefilter`, `drainwait`, `endpointhits`, `flagset`, `inflight`, `jobmetrics`, `jobqueue`, `latencypeak`, `leaderlease`, `licenseseats`, `metricsflush`, `ratecounter`, `releasegate`, `requestid`, `routetable`, `schemaloader`, `sessionstore`, `shutdownflag`, `tenantquota`, `walletledger`, `workerstats`
- **middle** (32)
  `apikeyrevoker`, `auditchain`, `backpressuregate`, `batchcommitter`, `breakerstate`, `bufferpool`, `certrotator`, `connpool`, `counterregistry`, `dedupefetch`, `deploybarrier`, `dlqspool`, `drainlatch`, `flagoverride`, `hedgedresult`, `idsequencer`, `indexbuilder`, `jobqueue`, `keyedmutex`, `leaderlease`, `metricflush`, `profilecache`, `replicalag`, `retrybudget`, `rolloutplan`, `routetable`, `sessiongc`, `shardedhits`, `subscriberfanout`, `tokenbucket`, `uploadwindow`, `warehouseslots`
- **senior** (30)
  `auditflusher`, `balancegate`, `bytesmeter`, `cartlock`, `catalogindex`, `configloader`, `drainsignal`, `featurematrix`, `handoffdesk`, `heartbeatclock`, `hitcounter`, `idallocator`, `ingestqueue`, `jobdedupe`, `leaderelect`, `leaseonce`, `ledgerposting`, `metricsnapshot`, `payloadscratch`, `pipelinegate`, `quotaledger`, `releasegate`, `renderbuffer`, `reqctxpool`, `rollingwindow`, `routecache`, `sessionregistry`, `sessionstats`, `slotpool`, `transferledger`
- **staff** (30)
  `admissionlimit`, `boxedcounter`, `bufferpool`, `bytesledger`, `casledger`, `condqueue`, `connlease`, `featuregate`, `gaugeshadow`, `mapinit`, `metricswindow`, `oncebootstrap`, `orderbookpair`, `peaktracker`, `poolreuse`, `poolzero`, `publishbarrier`, `queuecond`, `readerpressure`, `refrelease`, `rwbalance`, `schemaregistry`, `sessionmap`, `shardstats`, `snapshotpair`, `snapshotversion`, `spinflag`, `tokenmint`, `transferlocks`, `unlockpath`

### 04-context-and-cancellation
- **junior** (30)
  `abortupload`, `batchcutoff`, `cancelpropagation`, `chargeguard`, `childisolation`, `disconnectbeatstimeout`, `drainnotifications`, `exportrows`, `fetchinvoice`, `firstrow`, `firststop`, `gracefulshutdown`, `handlerscope`, `legacyclient`, `nextjob`, `paymentretry`, `publishevent`, `querystate`, `querytimeout`, `requestbudget`, `requestid`, `requestmeta`, `requesttimeout`, `retryattempt`, `revenuereport`, `servercontext`, `shutdowntwice`, `statusmapping`, `traceid`, `workerpool`
- **middle** (30)
  `apifallback`, `attemptdeadline`, `cachewarm`, `carrierquotes`, `cleanuphook`, `consumerdrain`, `deadlineheadroom`, `detachedaudit`, `failurecause`, `inflightwait`, `ingestpipeline`, `jobsupervisor`, `leaseheartbeat`, `migrationsteps`, `multipartabort`, `quorumwrite`, `readyzprobe`, `replicafanout`, `reportexport`, `retrybackoff`, `sessionrevoke`, `shardquery`, `shutdownorder`, `stepbudget`, `streamrelay`, `subscriptionmerge`, `tenantscope`, `throttlegate`, `tracecarrier`, `webhookdispatch`
- **senior** (30)
  `apiproxy`, `authrefresh`, `backupwindow`, `cachestampede`, `cardhold`, `datasyncstep`, `dispatchcause`, `exportstream`, `gatewaystatus`, `invoicefetch`, `ledgerbatch`, `mailerdrain`, `metricflush`, `notifyworker`, `orderpipeline`, `pricingcache`, `queuedrain`, `quorumcommit`, `refundcause`, `replicalag`, `requestbudget`, `resolverpool`, `searchfanout`, `sessionwatch`, `shardsweep`, `shipmentpoll`, `shutdowndrain`, `statementexport`, `tracespan`, `uploadresume`
- **staff** (30)
  `backgroundleak`, `budgetsplit`, `cachetree`, `cancelmidloop`, `causechain`, `childcancel`, `deadlineextend`, `deadlinesplit`, `deadlinezero`, `detachwrite`, `donereturn`, `errclassify`, `leasekeeper`, `pricesnapshot`, `rederivebackground`, `resultpublish`, `retryexpiry`, `semacquire`, `shardrebalance`, `shutdownwait`, `siblingcancel`, `sleepcancel`, `storedctx`, `streamcancel`, `tickerctx`, `uploadgroup`, `valueassert`, `valuekey`, `watchdogreset`, `watchregistry`

### 05-patterns-and-pitfalls
- **junior** (30)
  `alertdrain`, `apithrottle`, `auditsplit`, `backupupload`, `batchwriter`, `cachewarm`, `checksumpool`, `crawler`, `csvimport`, `deadletters`, `dnsresolve`, `emailqueue`, `errorfilter`, `filemanifest`, `healthcheck`, `healthpings`, `ingestpipeline`, `logcounts`, `logparse`, `metricsmerge`, `paymentcharge`, `pricefeed`, `replicawrite`, `reportjob`, `resizequeue`, `searchresults`, `shutdownonce`, `thumbnailfanout`, `tickfeed`, `uploadfeed`
- **middle** (30)
  `alertsampler`, `auditshipper`, `cachewarmer`, `carrierdispatch`, `catalogdrain`, `crawlbudget`, `csvimportstages`, `dbmigrationwaves`, `deadletterrouter`, `eventenrich`, `feedmergestream`, `invoicebatcher`, `logbroadcast`, `logindexstages`, `mailsemaphore`, `metricsrollup`, `mirrordownload`, `orderbridge`, `providerrace`, `pushnotifyfanout`, `receiptteesplit`, `replicaquorum`, `scattergather`, `searchreindex`, `sessioncleanup`, `shardbackupfanin`, `tenantbulkhead`, `thumbnailworkers`, `videoencodepool`, `webhookretry`
- **senior** (30)
  `auditbatchflush`, `batchbufferalias`, `bridgeignoresok`, `bulkheadshared`, `cacheloadlock`, `connpoolleak`, `dnsfirstwin`, `drainskipsinflight`, `ingestpipeline`, `initstampede`, `inventorytotals`, `ledgerlockorder`, `mergedropstail`, `metricfanin`, `orderedresequence`, `pushspawn`, `queuenoclose`, `ratelimiterburst`, `receiptpool`, `relaydropsvalues`, `reportwaitgroup`, `retrybudget`, `sessionmapwrite`, `settleerror`, `shardfaninclose`, `slotdoublerelease`, `suggesttake`, `teestarvessink`, `transformpanic`, `uploadsemaphore`
- **staff** (30)
  `apiratelimiter`, `backpressuredrop`, `batchpartial`, `boundedfanout`, `breakerhalfopen`, `cancelcascade`, `dedupettl`, `fairqueue`, `fanoutclose`, `graceperiod`, `hedgedreads`, `idempotentretry`, `inflightleak`, `ingeststages`, `leaderlease`, `ledgertransfer`, `mergeerrors`, `metricsbatcher`, `orderedmap`, `pendingacks`, `pipelinedrain`, `poolresults`, `prioritydrain`, `quotasemaphore`, `resultbuffer`, `shardaggregate`, `singleflightherd`, `stagetimeout`, `tokenrefill`, `workerpanic`

## 06-design-patterns-in-go
*200 puzzles · flat shape*

- **junior** (50)
  `adapterfactorymix`, `adapterreader`, `adapterstringer`, `builderpath`, `builderquery`, `builderstrategymix`, `chainhandlers`, `chainlogging`, `commandinvoke`, `commandmacro`, `compositecount`, `compositesize`, `decorateadaptermix`, `decoratecount`, `decoratelogger`, `facadeinit`, `facadeorder`, `facadeproxymix`, `factorycodec`, `factoryobservermix`, `factoryshape`, `failfastrequired`, `failfastvalidate`, `futuredone`, `futurevalue`, `iterfacademix`, `itermap`, `iterslice`, `observernotify`, `observersingletonmix`, `observertyped`, `optbuildermix`, `optlogger`, `optserver`, `poolbuffer`, `poolworker`, `proxycount`, `proxyreadonly`, `pubsubcount`, `pubsubtopics`, `registrylist`, `registryregister`, `singletonclock`, `singletonconfig`, `singletonitermix`, `statemachine`, `statetraffic`, `strategydecoratemix`, `strategyprice`, `strategysort`
- **middle** (50)
  `adapterfuncsig`, `adapterwriterto`, `builderdefaults`, `buildererr`, `chainbuilder`, `chaincommandmix`, `chainfallthrough`, `commandredo`, `commandstatemix`, `commandundo`, `compositefailfastmix`, `compositefind`, `compositevisit`, `decoratechain`, `decorateretry`, `facadeerrwrap`, `facadeshutdown`, `factoryerr`, `factoryregistryfn`, `failfastdeps`, `failfastoptmix`, `failfasttimeout`, `futureall`, `futureerr`, `futureregistrymix`, `iterfilter`, `iterpairs`, `observeronce`, `observerunsub`, `optgroup`, `optvalidate`, `poolbounded`, `poolpubsubmix`, `poolreset`, `proxycache`, `proxychainmix`, `proxylazy`, `pubsubbuffer`, `pubsubclose`, `pubsubfuturemix`, `registrycompositemix`, `registrydup`, `registryunregister`, `singletonerrinit`, `singletonreset`, `stateevents`, `stateguard`, `statepoolmix`, `strategycompose`, `strategyregistry`
- **senior** (50)
  `adaptereofbug`, `adapterobserverbug`, `adaptershortreadbug`, `builderdecoratebug`, `builderptrreceiverbug`, `builderreusebug`, `chainnextnilbug`, `chainshortcircuitbug`, `commandcapturebug`, `commandundoorderbug`, `compositecyclebug`, `compositeleafbug`, `decoratedoublewrapbug`, `decoratefactorybug`, `decorateorderbug`, `facadechainbug`, `facadepartialbug`, `facadeswallowbug`, `factorynilifacebug`, `factorysharedinstancebug`, `factorysingletonbug`, `failfastlatebug`, `failfastretrybug`, `futuredoubleresolvebug`, `futurenilzerobug`, `iterproxybug`, `iterresumebug`, `iterstopbug`, `observeriterbug`, `observermutatebug`, `observerpanicbug`, `optaliasbug`, `optdefaultorderbug`, `optstrategybug`, `poolputnilbug`, `poolresetbug`, `proxynegativecachebug`, `proxystalebug`, `pubsubdropbug`, `pubsubunsubbug`, `registryinitorderbug`, `registrymutatebug`, `singletondoublebug`, `singletonfacadebug`, `singletoninitorderbug`, `statereentrybug`, `statestuckbug`, `strategyadapterbug`, `strategydefaultbug`, `strategystatebug`
- **staff** (50)
  `adapteralloccopybug`, `adapterbufferbug`, `builderclonebug`, `buildergrowbug`, `chaincontextbug`, `chainrebuildbug`, `chainstatebug`, `commandbatchbug`, `commandpoolbug`, `commandqueuebug`, `compositedepthbug`, `compositeoptbug`, `compositewalkallocbug`, `decoratecopybug`, `decoratepassthroughbug`, `facadeseqbug`, `facadetimeoutbug`, `factoryreflectbug`, `factorytablebug`, `failfastbreakerbug`, `failfastbuilderbug`, `failfasthalfopenbug`, `futurechainbug`, `futurecompositebug`, `futurectxbug`, `iterpullclosebug`, `itertreelazybug`, `observerlockbug`, `observerslowbug`, `optsharedslicebug`, `optzeroallocbug`, `poolescapebug`, `poolfuturebug`, `poolretaingrowbug`, `proxycommandbug`, `proxylockstormbug`, `proxysingleflightbug`, `pubsubbroadcastbug`, `pubsubfanoutbug`, `pubsubregistrybug`, `registryallocbug`, `registryfailfastbug`, `registryrwbug`, `singletonhotreadbug`, `singletononcecopybug`, `stateconcurrentbug`, `statepubsubbug`, `statetablebug`, `strategyhotpathbug`, `strategylookupbug`

## 07-performance-engineering
*200 puzzles · flat shape*

- **junior** (50)
  `allocsonce`, `allocsperop`, `amdahlbound`, `arrayvsslice`, `benchbytesop`, `benchcompare`, `benchfixedinput`, `benchloop`, `benchreportallocs`, `benchresettimer`, `benchsink`, `benchsubrun`, `bestofn`, `boxedintcount`, `buildervsconcat`, `byteappend`, `copyvsappend`, `cumsum`, `cyclebudget`, `escapebufarg`, `fieldpad`, `flatsum`, `funcselftime`, `growonce`, `hotpathshare`, `ifaceallocount`, `joinvsloop`, `latencyavg`, `mapclearreuse`, `nsperop`, `opsperiter`, `preallocmap`, `preallocslice`, `profilefilter`, `profilelabelsum`, `profilepercent`, `profilesort`, `regressionflag`, `samplecount`, `sliceheadercopy`, `sliceresetreuse`, `speedupratio`, `stringbytesconv`, `structsizeorder`, `throughputcalc`, `timerbudget`, `topnhot`, `valuevspointer`, `warmupdrop`, `zeroalloccheck`
- **middle** (50)
  `allocratecalc`, `arenaslice`, `atomiccounter`, `batchflush`, `blockprofagg`, `bucketcounts`, `bufreuse`, `callgraphedge`, `chunkedreader`, `contentionrank`, `fanoutbatch`, `foldcollapse`, `gcbudget`, `gcpausesum`, `goroutinestates`, `heapgrowthrate`, `histmerge`, `inlinemark`, `latencyhist`, `latencytrim`, `movingavg`, `mutexprofagg`, `mutexvsatomic`, `outlierdrop`, `p50p90p99`, `pipelinestage`, `poolreset`, `poolwrapper`, `profilediff`, `profilemerge`, `profilenormalize`, `profiletotalpct`, `quantileinterp`, `ratewindow`, `ringbufwriter`, `rwlockread`, `samplesymbolize`, `schedlatency`, `scratchbuf`, `selfvscum`, `semaphoregate`, `sharedcounter`, `smallmapcache`, `stackfold`, `stringinterner`, `striped`, `tdigestlite`, `tracespanmerge`, `tracespanoverlap`, `workerpoolsize`
- **senior** (50)
  `allocratewindowbug`, `atomicreadmodifybug`, `avgofavgbug`, `batchflushlostbug`, `benchsetupallocbug`, `blockratecountbug`, `bnassizebug`, `bnignoredbug`, `bufaliasbug`, `bytesopwrongbug`, `cachestalebug`, `chunkreaderboundbug`, `counterracebug`, `cumdoublecountbug`, `deferinloopbug`, `diffsignbug`, `filterinplacebug`, `foldjoinbug`, `gcpauseoverlapbug`, `histbucketedgebug`, `histmergewidthbug`, `internerkeybug`, `labelsumkeybug`, `latencyunitbug`, `lockheldcallbug`, `medianevenbug`, `mergelostsamplebug`, `movingavgwindowbug`, `outliertrimbug`, `percentileindexbug`, `poolgrowbug`, `poolnoresetbug`, `profilepctbasebug`, `quantileinterpbug`, `ratewindowdivbug`, `reportallocsscopebug`, `resetlenbug`, `resettimerskipbug`, `ringoverwritebug`, `scratchsharebug`, `selftimeleakbug`, `semaphorereleasebug`, `sinkmissingbug`, `spanendbeforestartbug`, `subbenchsharedstatebug`, `symbolizeoffbug`, `timerbeforesetupbug`, `topntiebug`, `warmupcountedbug`, `workerleakbug`
- **staff** (50)
  `allocceilingbug`, `arenareusebug`, `atomicpaddingbug`, `batchsizescalebug`, `blockprofscalebug`, `byteslicereusebug`, `callgraphcyclebug`, `chunkedcopybug`, `contentionrankstablebug`, `copyonwritealiasbug`, `cumcyclecountbug`, `diffbaselinealiasbug`, `falsesharingbug`, `fanoutcancelbug`, `flatmapresizebug`, `foldquadraticbug`, `gcbudgetscalebug`, `growthdoublingbug`, `histdynamicbucketbug`, `histoverflowbug`, `ifaceboxhotloopbug`, `labelcardinalitybug`, `latencyringcapbug`, `lockgranularitybug`, `mapkeyallocbug`, `mergesamplescalebug`, `mutexprofratebug`, `percentiletiebreakbug`, `pipelinebackpressurebug`, `poolcapleakbug`, `poolputaliasbug`, `preallocignoredbug`, `profileindexrebuildbug`, `quadraticappendbug`, `quantilebignbug`, `ratecounterwrapbug`, `rwlockstarvebug`, `scratchescapebug`, `semaphorefairbug`, `sketchprecisionbug`, `spinbackoffbug`, `streamingmedianbug`, `stringbuildergrowbug`, `stripedhashbug`, `symbolcachekeybug`, `tdigestmergebug`, `timewindowevictbug`, `topnheapbug`, `workerpoolresizebug`, `zerocopyslicebug`

## 08-advanced-topics
*240 puzzles · flat shape*

- **junior** (60)
  `alignments`, `appendcap`, `boolbox`, `builder`, `bytesandrunes`, `bytestostring`, `byvalue`, `capgrew`, `chunk`, `clearmap`, `cloneints`, `copyarray`, `countbyte`, `dedupesorted`, `derefsafe`, `fieldcount`, `fieldnames`, `fillshared`, `growslice`, `headtail`, `inplacefilter`, `kindof`, `lastindex`, `localarray`, `mapdelete`, `mapget`, `mapprealloc`, `nilout`, `offsetof`, `outparam`, `poolscratch`, `prealloc`, `repeatbytes`, `resetbuf`, `retptr`, `rowat`, `rows`, `runelen`, `samearray`, `samepointee`, `sentinelerr`, `setfield`, `shrink`, `sizeof`, `sliceandarray`, `sliceshape`, `stringdata`, `stringtobytes`, `structalign`, `structsize`, `sumlocal`, `swapends`, `swapptr`, `taglookup`, `trimprefix`, `truncate`, `typename`, `upperascii`, `zerocheck`, `zeroslice`
- **middle** (60)
  `alignment`, `appendcopy`, `appendints`, `appendto`, `appendzero`, `arrayptr`, `boxvalues`, `bufinloop`, `bytesasint32`, `bytescompare`, `bytescontains`, `bytesequal`, `bytesjoin`, `callfn`, `closurecapture`, `compactmap`, `concatloop`, `copyinto`, `cutbytes`, `cutlast`, `deleteat`, `deleteinrange`, `fieldbyname`, `fieldkinds`, `fieldptr`, `fieldsview`, `groupby`, `growexact`, `insertat`, `int32view`, `jsonname`, `mapappend`, `mapinvert`, `mapkeys`, `mergemaps`, `mergemaps2`, `nonzerofields`, `padwaste`, `rangecopy`, `reflectlen`, `reflectset`, `reflectsum`, `reorder`, `ringbuf`, `runetruncate`, `safeappend`, `samestring`, `setallints`, `sharedarray`, `shiftleft`, `stringview`, `structclone`, `tagdecode`, `trimbytes`, `typesizes`, `uint32at`, `unsafeslice`, `valuebytes`, `valuereceiver`, `zerofill`
- **senior** (60)
  `alignassert`, `alignedcopy`, `appendall`, `bigscratch`, `bufferreset`, `builderreuse`, `capassume`, `chunkeach`, `closureretain`, `concatexact`, `copybound`, `dedupsorted`, `deepequalcost`, `deferloop`, `dropwhenfull`, `embeddedfields`, `encodeexact`, `escapecallback`, `fieldindex`, `filterretain`, `flushwriter`, `freezebytes`, `growcheck`, `growonce`, `ifaceescape`, `interncache`, `kindcache`, `linebuf`, `mapfield`, `mapvalueretain`, `maxline`, `noescapesort`, `pointerwalk`, `poolbound`, `poolbytes`, `pooledreader`, `poolreset`, `popretain`, `ptrperitem`, `putuint32`, `readuint64`, `ringwrite`, `scannerbuffer`, `scratchreuse`, `setcheck`, `settableslice`, `skipunexported`, `slicelen`, `splitcount`, `streamcount`, `stringalias`, `structroundtrip`, `tagvalidate`, `takestr`, `typednil`, `uintptrhold`, `uniqorder`, `viewretain`, `walkfields`, `zerostrings`
- **staff** (60)
  `alignup`, `arena`, `arenaalign`, `arenastrings`, `atomicsnapshot`, `batchedcounter`, `batchflush`, `boundedcache`, `boundedqueue`, `boundedwork`, `chunkworkers`, `copyonwrite`, `cowconfig`, `deadlinepool`, `decodecache`, `deepcopy`, `encodecache`, `falseshare`, `fanin`, `fanoutsum`, `fastdispatch`, `fielddiff`, `genericcache`, `genericpool`, `hotaggregate`, `hotpathgeneric`, `interncap`, `lazyinit`, `lrucache`, `mapcompact`, `mapshrink`, `mergesorted`, `methodcache`, `oncevalue`, `paddedcounters`, `parseints`, `perworkerbuf`, `pipeline`, `poolalias`, `queuedrain`, `recordbytes`, `ringpool`, `semaphore`, `shardedcounter`, `shardedset`, `sharedscratch`, `sharedview`, `singleflight`, `splitviews`, `stripedbuffers`, `structbytes`, `structview`, `tokenbucket`, `typedclone`, `typeregistry`, `viewcompact`, `viewsafety`, `workerpartials`, `zerocopykeys`, `zerocopyparse`

---

**Total puzzles:** 2252.
