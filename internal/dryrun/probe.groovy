// Written by jenkins-upgrade into the rehearsal container only. It
// records what this Jenkins loaded and what it could not, in a JSON file the
// tool reads back with "docker cp". It changes nothing.
import groovy.json.JsonOutput
import hudson.init.InitMilestone
import jenkins.model.Jenkins

// instance is the running Jenkins. Jenkins.get() arrived in 2.98; older
// cores only have getInstance().
def instance = { ->
    try {
        Jenkins.get()
    } catch (MissingMethodException e) {
        Jenkins.getInstance()
    }
}

// where names a saveable thing the way an administrator would look for it.
def where = { k ->
    if (k instanceof hudson.model.Item) return k.fullName
    if (k instanceof hudson.model.Run) return k.parent.fullName + ' #' + k.number
    if (k instanceof jenkins.model.Jenkins) return '(global configuration)'
    if (k instanceof hudson.model.Node) return '(node ' + k.nodeName + ')'
    return String.valueOf(k)
}

def write = { Map out ->
    def f = new File(instance().rootDir, 'jenkins-upgrade-probe.json')
    def tmp = new File(f.path + '.tmp')
    tmp.text = JsonOutput.toJson(out)
    tmp.renameTo(f)
}

def collect = { boolean done ->
    def out = [completed: done]
    def errors = []
    try {
        def j = instance()
        out.version = Jenkins.VERSION
        out.java = System.getProperty('java.version')
        def pm = j.pluginManager
        out.plugins = pm.plugins.collect { p ->
            [name: p.shortName, version: p.version, active: p.isActive(), enabled: p.isEnabled()]
        }
        out.failed = pm.failedPlugins.collect { f ->
            def chain = []
            def c = f.cause
            while (c != null && chain.size() < 8) {
                chain << (c.getClass().name + ': ' + (c.message ?: ''))
                if (c.cause == null || c.cause.is(c)) break
                c = c.cause
            }
            [name: f.name, causes: chain]
        }
        def root = j.rootDir.toPath()
        try {
            out.items = j.getAllItems(hudson.model.Item).collect { root.relativize(it.rootDir.toPath()).toString() }
        } catch (Throwable t) { errors << ('items: ' + t) }
        try {
            def odm = j.getExtensionList(hudson.diagnosis.OldDataMonitor).get(0)
            out.unreadable = odm.data.findAll { k, v -> v?.extra }.collect { k, v ->
                [item: where(k), path: (k instanceof hudson.model.Item) ? root.relativize(k.rootDir.toPath()).toString() : '', problem: v.extra]
            }
        } catch (Throwable t) { errors << ('old data: ' + t) }
        if (done) {
            try {
                out.monitors = j.administrativeMonitors.findAll { m ->
                    try { m.isEnabled() && m.isActivated() } catch (Throwable t) { false }
                }.collect { m -> [id: m.id, name: m.displayName] }
            } catch (Throwable t) { errors << ('monitors: ' + t) }
        }
    } catch (Throwable t) {
        errors << t.toString()
    }
    out.probeErrors = errors
    write(out)
    out
}

// checkPipelines looks at the pipelines jenkins-upgrade copied from the
// last successful build of each job (only in a rehearsal; a real controller
// has no such directory). It runs nothing: it compiles each script, with
// the shared library code that build used, and looks up every step that
// build ran. What fails here worked on the version the controller runs.
def checkPipelines = { File dir ->
    def j = instance()
    def libs = new File(dir, 'libs')
    def results = []
    dir.listFiles().findAll { it.isDirectory() && it.name ==~ /\d+/ }.sort { it.name as int }.each { d ->
        def r = [job: '', build: '', scripts: 0, compile: [], missingSteps: []]
        try {
            def meta = new File(d, 'job.txt').readLines()
            r.job = meta[0]
            r.build = meta.size() > 1 ? meta[1] : ''
            def gcl = new GroovyClassLoader(j.pluginManager.uberClassLoader)
            def vars = []
            new File(d, 'libs.txt').with { f -> f.exists() ? f.readLines() : [] }.findAll { it }.each { lib ->
                def src = new File(new File(libs, lib), 'src')
                if (src.isDirectory()) gcl.addClasspath(src.path)
                def v = new File(new File(libs, lib), 'vars')
                if (v.isDirectory()) v.eachFile { if (it.name.endsWith('.groovy')) vars << it }
            }
            def scripts = []
            d.eachFileRecurse { if (it.isFile() && it.name.endsWith('.groovy')) scripts << it }
            scripts.addAll(vars)
            scripts.each { f ->
                r.scripts++
                def cc = new org.codehaus.groovy.control.CompilerConfiguration()
                def ic = new org.codehaus.groovy.control.customizers.ImportCustomizer()
                ic.addImports('org.jenkinsci.plugins.workflow.libs.Library')
                cc.addCompilationCustomizers(ic)
                def cu = new org.codehaus.groovy.control.CompilationUnit(cc, null, gcl)
                cu.addSource(f.name, f.text)
                try {
                    cu.compile(org.codehaus.groovy.control.Phases.CLASS_GENERATION)
                } catch (Throwable t) {
                    def name = f.path.startsWith(libs.path) ? 'library ' + libs.toPath().relativize(f.toPath()) : d.toPath().relativize(f.toPath()).toString()
                    def msg = (t.message ?: t.toString()).readLines().findAll { it.trim() && !it.startsWith('startup failed') }.take(4).join(' ')
                    r.compile << [script: name, error: msg]
                }
            }
            def steps = new File(d, 'steps.txt')
            if (steps.exists()) {
                steps.readLines().findAll { it }.each { id ->
                    if (j.getDescriptor(id) == null) r.missingSteps << id
                }
            }
        } catch (Throwable t) {
            r.error = t.toString()
        }
        results << r
    }
    results
}

// asSystem runs body with full rights. Without them, getAllItems leaves out
// every item the anonymous user cannot read, which on a secured controller
// is all of them.
def asSystem = { Closure body ->
    def ctx
    try {
        ctx = hudson.security.ACL.as2(hudson.security.ACL.SYSTEM2)
    } catch (MissingPropertyException | MissingMethodException e) {
        ctx = hudson.security.ACL.as(hudson.security.ACL.SYSTEM) // before 2.266
    }
    try {
        body()
    } finally {
        ctx.close()
    }
}

// Write once now, in case Jenkins never finishes starting, and again once
// it has.
asSystem { collect(false) }
Thread.start('jenkins-upgrade-probe') {
    def deadline = System.currentTimeMillis() + 30 * 60 * 1000
    while (instance().initLevel != InitMilestone.COMPLETED && System.currentTimeMillis() < deadline) {
        sleep(500)
    }
    sleep(3000)
    asSystem {
        def out = collect(true)
        def dir = new File(instance().rootDir, 'jenkins-upgrade-pipelines')
        if (dir.isDirectory()) {
            try {
                out.pipelines = checkPipelines(dir)
            } catch (Throwable t) {
                out.probeErrors << ('pipelines: ' + t)
                out.pipelines = []
            }
            write(out)
        }
    }
}
