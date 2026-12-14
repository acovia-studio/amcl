package core

import "sort"

// Every remote service used by the launcher lives here. Keep host bases as
// constants so the mirror table and the endpoint URLs share one source.
const (
	Version    = "0.1.0"
	ProjectURL = "https://github.com/acovia-studio/amcl"

	MojangPistonMetaBase   = "https://piston-meta.mojang.com"
	MojangLauncherMetaBase = "https://launchermeta.mojang.com"
	MojangPistonDataBase   = "https://piston-data.mojang.com"
	MojangResourcesBase    = "https://resources.download.minecraft.net"
	MojangLibrariesBase    = "https://libraries.minecraft.net"

	VersionManifestURL = MojangPistonMetaBase + "/mc/game/version_manifest_v2.json"

	FabricMetaURL = "https://meta.fabricmc.net/v2"
	QuiltMetaURL  = "https://meta.quiltmc.org/v3"

	ForgePromotionsURL = "https://files.minecraftforge.net/net/minecraftforge/forge/promotions_slim.json"
	ForgeMavenBase     = "https://maven.minecraftforge.net"
	ForgeMetadataURL   = ForgeMavenBase + "/net/minecraftforge/forge/maven-metadata.xml"

	NeoForgeMavenBase   = "https://maven.neoforged.net/releases"
	NeoForgeMetadataURL = NeoForgeMavenBase + "/net/neoforged/neoforge/maven-metadata.xml"

	ModrinthAPIBase   = "https://api.modrinth.com/v2"
	CurseForgeAPIBase = "https://api.curseforge.com/v1"

	MicrosoftDeviceCodeURL = "https://login.microsoftonline.com/consumers/oauth2/v2.0/devicecode"
	MicrosoftTokenURL      = "https://login.microsoftonline.com/consumers/oauth2/v2.0/token"

	XboxUserAuthURL      = "https://user.auth.xboxlive.com/user/authenticate"
	XboxUserRelyingParty = "http://auth.xboxlive.com"
	XboxXSTSURL          = "https://xsts.auth.xboxlive.com/xsts/authorize"
	XSTSRelyingParty     = "rp://api.minecraftservices.com/"
	MinecraftLoginURL    = "https://api.minecraftservices.com/authentication/login_with_xbox"
	MinecraftProfileURL  = "https://api.minecraftservices.com/minecraft/profile"

	BMCLAPIBase       = "https://bmclapi2.bangbang93.com"
	BMCLAPIMavenBase  = BMCLAPIBase + "/maven"
	BMCLAPIAssetsBase = BMCLAPIBase + "/assets"
)

const (
	userAgent       = "acovia-amcl/" + Version
	versionManifest = "version_manifest_v2.json"
)

// mirrorHosts maps official URL prefixes to a mirror. Key order is irrelevant:
// mirrorRoutes sorts prefixes by length once at startup.
var mirrorHosts = map[string]map[string]string{
	"bmclapi": {
		MojangPistonMetaBase:                     BMCLAPIBase,
		MojangLauncherMetaBase:                   BMCLAPIBase,
		MojangPistonDataBase:                     BMCLAPIBase,
		MojangLibrariesBase:                      BMCLAPIMavenBase,
		MojangResourcesBase:                      BMCLAPIAssetsBase,
		ForgeMavenBase:                           BMCLAPIMavenBase,
		"https://files.minecraftforge.net/maven": BMCLAPIMavenBase,
	},
}

type mirrorRoute struct {
	prefix string
	base   string
}

var mirrorRoutes = buildMirrorRoutes()

func buildMirrorRoutes() map[string][]mirrorRoute {
	routes := make(map[string][]mirrorRoute, len(mirrorHosts))
	for name, hosts := range mirrorHosts {
		prefixes := make([]string, 0, len(hosts))
		for prefix := range hosts {
			prefixes = append(prefixes, prefix)
		}
		sort.Slice(prefixes, func(i, j int) bool {
			return len(prefixes[i]) > len(prefixes[j])
		})
		list := make([]mirrorRoute, 0, len(prefixes))
		for _, prefix := range prefixes {
			list = append(list, mirrorRoute{prefix: prefix, base: hosts[prefix]})
		}
		routes[name] = list
	}
	return routes
}

func IsMirror(name string) bool {
	if name == "" || name == DefaultDownloadMirror {
		return true
	}
	_, ok := mirrorHosts[name]
	return ok
}

func ForgeInstallerURL(minecraftVersion, forgeVersion string) string {
	return ForgeMavenBase + "/net/minecraftforge/forge/" + minecraftVersion + "-" + forgeVersion +
		"/forge-" + minecraftVersion + "-" + forgeVersion + "-installer.jar"
}

func NeoForgeInstallerURL(version string) string {
	return NeoForgeMavenBase + "/net/neoforged/neoforge/" + version +
		"/neoforge-" + version + "-installer.jar"
}
