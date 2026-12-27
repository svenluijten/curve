<?php

// Installed by `curve install`; remove it with `curve uninstall`.
//
// Herd serves a.b.project.test from the "project" link unless a link is named exactly "a.b.project".
// This driver serves it from "b.project" instead when that link exists.

namespace Valet\Drivers\Custom;

use Valet\Drivers\ValetDriver;

class CurveValetDriver extends ValetDriver
{
    /** @var ValetDriver|null The driver that serves the site we redirect the request to. */
    private $inner;

    public function serves(string $sitePath, string $siteName, string $uri): bool
    {
        // The longest linked name wins. Herd itself handles names without a dot.
        for ($name = strtolower($siteName); strpos($name, '.') !== false; $name = explode('.', $name, 2)[1]) {
            $path = realpath(VALET_HOME_PATH.'/Sites/'.$name);
            if ($path === false || ! is_dir($path)) {
                continue;
            }
            if ($path === $sitePath) {
                return false; // Herd already found the right folder.
            }

            // This runs our own serves() again, which returns false now that the path is right.
            $this->inner = ValetDriver::assign($path, $siteName, $uri);

            // Herd's server.php passes this global to every later driver call.
            $GLOBALS['valetSitePath'] = $path;

            return true;
        }

        return false;
    }

    // Herd also calls this one before serves().
    public function mutateUri(string $uri): string
    {
        return $this->inner ? $this->inner->mutateUri($uri) : $uri;
    }

    public function loadServerEnvironmentVariables(string $sitePath, string $siteName): void
    {
        $this->inner->loadServerEnvironmentVariables($sitePath, $siteName);
    }

    public function beforeLoading(string $sitePath, string $siteName, string $uri): void
    {
        $this->inner->beforeLoading($sitePath, $siteName, $uri);
    }

    public function isStaticFile(string $sitePath, string $siteName, string $uri)
    {
        return $this->inner->isStaticFile($sitePath, $siteName, $uri);
    }

    public function serveStaticFile(string $staticFilePath, string $sitePath, string $siteName, string $uri): void
    {
        $this->inner->serveStaticFile($staticFilePath, $sitePath, $siteName, $uri);
    }

    public function frontControllerPath(string $sitePath, string $siteName, string $uri): ?string
    {
        return $this->inner->frontControllerPath($sitePath, $siteName, $uri);
    }
}
