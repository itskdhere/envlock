import type { ReactNode } from "react";
import { asMarkdown } from "fumadocs-core/server";
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "fumadocs-ui/components/tabs";
import { ServerCodeBlock } from "fumadocs-ui/components/codeblock.rsc";
import Apple from "@thesvg/react/apple";
import GnuBash from "@thesvg/react/gnu-bash";
import Go from "@thesvg/react/go";
import Homebrew from "@thesvg/react/homebrew";
import Linux from "@thesvg/react/linux";
import PowerShell from "@thesvg/react/powershell";
import Windows from "@thesvg/react/windows";
import { codeThemes } from "@/lib/shared";

type Action = "install" | "update" | "uninstall";
type Method = {
  name: string;
  icon: ReactNode;
  commands: Record<Action, string>;
};

const homebrew: Method = {
  name: "Homebrew",
  icon: <Homebrew variant="mono" />,
  commands: {
    install: "brew install itskdhere/tap/envlock",
    update: "brew upgrade envlock",
    uninstall: "brew uninstall envlock",
  },
};
const winget: Method = {
  name: "WinGet",
  icon: (
    <img src="/winget.png" alt="" width={16} height={16} className="size-4" />
  ),
  commands: {
    install: "winget install itskdhere.envlock",
    update: "winget upgrade itskdhere.envlock",
    uninstall: "winget uninstall itskdhere.envlock",
  },
};
const shell: Method = {
  name: "Bash script",
  icon: <GnuBash variant="mono" />,
  commands: {
    install: "curl -fsSL https://envlock.itskdhere.com/install | bash",
    update: "curl -fsSL https://envlock.itskdhere.com/install | bash",
    uninstall: "curl -fsSL https://envlock.itskdhere.com/uninstall | bash",
  },
};
const powershell: Method = {
  name: "PowerShell script",
  // theSVG's PowerShell is colour-only: hide the shadow, fill the body, cut out the ">_"
  icon: (
    <PowerShell className="[&>path:nth-of-type(1)]:hidden [&>path:nth-of-type(2)]:fill-current [&>path:nth-of-type(n+3)]:fill-fd-secondary" />
  ),
  commands: {
    install: "irm https://envlock.itskdhere.com/install | iex",
    update: "irm https://envlock.itskdhere.com/install | iex",
    uninstall: "irm https://envlock.itskdhere.com/uninstall | iex",
  },
};
const go: Method = {
  name: "Go",
  icon: <Go variant="mono" viewBox="0 7.4 24 9.2" className="h-2.5! w-auto!" />,
  commands: {
    install: "go install github.com/itskdhere/envlock@latest",
    update: "go install github.com/itskdhere/envlock@latest",
    uninstall: 'rm "$(go env GOPATH)/bin/envlock"',
  },
};
const goWindows: Method = {
  ...go,
  commands: {
    ...go.commands,
    uninstall: 'rm "$(go env GOPATH)/bin/envlock.exe"',
  },
};

const systems = [
  {
    value: "macos",
    name: "macOS",
    icon: <Apple variant="mono" />,
    methods: [homebrew, shell, go],
  },
  {
    value: "linux",
    name: "Linux",
    icon: <Linux variant="mono" />,
    methods: [homebrew, shell, go],
  },
  {
    value: "windows",
    name: "Windows",
    icon: <Windows className="[&_path]:fill-current" />,
    methods: [winget, powershell, goWindows],
  },
];

const toValue = (name: string) => name.toLowerCase().replace(/\s+/g, "-");

function Label({ icon, name }: { icon: ReactNode; name: string }) {
  return (
    <>
      {icon}
      <span className="max-sm:sr-only">{name}</span>
    </>
  );
}

function MethodTabs({
  methods,
  action,
}: {
  methods: Method[];
  action: Action;
}) {
  return (
    <Tabs
      groupId="install-method"
      defaultValue={toValue(methods[0].name)}
      className="my-0 flex-1 rounded-none border-0 max-sm:border-t"
    >
      <TabsList className="px-6">
        {methods.map((m) => (
          <TabsTrigger key={m.name} value={toValue(m.name)}>
            <Label icon={m.icon} name={m.name} />
          </TabsTrigger>
        ))}
      </TabsList>
      {methods.map((m) => (
        <TabsContent
          key={m.name}
          value={toValue(m.name)}
          className="m-2 flex flex-1 flex-col [&>figure]:flex [&>figure]:flex-1 [&>figure]:flex-col [&>figure]:justify-center [&>figure>div:first-child]:top-1/2 [&>figure>div:first-child]:right-3 [&>figure>div:first-child]:-translate-y-1/2 [&>figure>div:first-child_svg]:size-5"
        >
          {/* bash even for winget/irm: the PowerShell grammar leaves them uncoloured */}
          <ServerCodeBlock
            lang="bash"
            themes={codeThemes}
            code={m.commands[action]}
          />
        </TabsContent>
      ))}
    </Tabs>
  );
}

function OsTabs({ defaultOs, action }: { defaultOs: string; action: Action }) {
  return (
    <Tabs
      groupId="install-os"
      defaultValue={defaultOs}
      className="my-0 sm:flex-row"
    >
      <TabsList className="px-6 sm:flex-col sm:gap-0 sm:border-e sm:px-0 sm:py-1.5">
        {systems.map((s) => (
          <TabsTrigger
            key={s.value}
            value={s.value}
            className="sm:border-b-0 sm:border-s-2 sm:px-4 sm:py-1.5"
          >
            <Label icon={s.icon} name={s.name} />
          </TabsTrigger>
        ))}
      </TabsList>
      {systems.map((s) => (
        <TabsContent
          key={s.value}
          value={s.value}
          className="flex min-w-0 flex-1 flex-col rounded-none bg-transparent p-0"
        >
          <MethodTabs methods={s.methods} action={action} />
        </TabsContent>
      ))}
    </Tabs>
  );
}

// Static HTML can't know the OS, so InstallTabs renders a copy per OS and this pre-paint script (root
// layout <head>) shows the detected one. It also clears saved tab choices so each load starts from detection.
export const pickOs = `try{sessionStorage.removeItem('install-os');sessionStorage.removeItem('install-method')}catch(e){}var p=(navigator.userAgentData&&navigator.userAgentData.platform)||navigator.platform||'';document.documentElement.setAttribute('data-install-os',/^win/i.test(p)?'windows':/linux|android|cros|chrome os/i.test(p)?'linux':'macos')`;

const visibility: Record<string, string> = {
  macos:
    "[html[data-install-os=linux]_&]:hidden [html[data-install-os=windows]_&]:hidden",
  linux: "hidden [html[data-install-os=linux]_&]:block",
  windows: "hidden [html[data-install-os=windows]_&]:block",
};

export function InstallTabs({
  action = "install",
  className,
}: {
  action?: Action;
  className?: string;
}) {
  if (asMarkdown()) {
    return systems
      .map(
        (s) =>
          `- **${s.name}**\n` +
          s.methods
            .map((m) => `  - ${m.name}: \`${m.commands[action]}\``)
            .join("\n")
      )
      .join("\n");
  }

  return (
    <div className={className}>
      {systems.map((s) => (
        <div key={s.value} className={visibility[s.value]}>
          <OsTabs defaultOs={s.value} action={action} />
        </div>
      ))}
    </div>
  );
}
