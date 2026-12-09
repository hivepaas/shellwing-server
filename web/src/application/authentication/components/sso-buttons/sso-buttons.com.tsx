import { type ComponentType } from "react";

import { AppleIcon, GiteaIcon, GithubIcon, GitlabIcon, GoogleIcon, MicrosoftIcon } from "@/assets/icons";
import { DeviceInfo } from "@infrastructure/device";
import { KeyRound } from "lucide-react";
import { useSearchParams } from "react-router";

import { getSafeNextPathOf } from "@application/shared/utils";

import { type LoginOption } from "@application/authentication/domain";

import { Button } from "@/components/ui/button";

/**
 * The providers one signs in with, or creates an account with: one whose email
 * has no account is offered one to confirm. Where the person was going (`next`)
 * comes along, through the provider and back.
 */
export function SsoButtons({ loginOptions, trustDevice = false }: Props) {
    const [params] = useSearchParams();

    async function signInWith(option: LoginOption) {
        const url = new URL(option.authURL, window.location.origin);
        const next = getSafeNextPathOf(params);
        if (next !== null) {
            url.searchParams.set("next", next);
        }
        // A trusted device is not asked for the passcode again for a while,
        // after a provider's sign-in as after a password.
        const deviceId = trustDevice ? await new DeviceInfo().getFingerprint() : undefined;
        if (deviceId) {
            url.searchParams.set("trustedDeviceId", deviceId);
        }
        window.location.href = url.toString();
    }

    return (
        <>
            {loginOptions.map(option => (
                <Button
                    key={option.authURL}
                    variant="outline"
                    type="button"
                    onClick={() => {
                        void signInWith(option);
                    }}
                >
                    <ProviderIcon icon={option.icon} />
                    Continue with {option.name}
                </Button>
            ))}
        </>
    );
}

/** The providers with a mark of their own, by the icon the server names. */
const PROVIDER_ICONS = new Map<string, ComponentType>([
    ["github", GithubIcon],
    ["gitlab", GitlabIcon],
    ["gitea", GiteaIcon],
    ["google", GoogleIcon],
    ["microsoft-online", MicrosoftIcon],
    ["apple", AppleIcon],
]);

/** A provider's mark, or a key for one without its own (an OpenID Connect provider, say). */
function ProviderIcon({ icon }: { icon: string }) {
    const Icon = PROVIDER_ICONS.get(icon) ?? KeyRound;
    return <Icon />;
}

interface Props {
    loginOptions: LoginOption[];
    /** The sign-in page's "Trust this device". */
    trustDevice?: boolean;
}
