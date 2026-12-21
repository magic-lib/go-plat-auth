import * as Conf from "@/Conf";

/**
 * The default footer. It used to show "Powered by" with the Casdoor wordmark and
 * a link to casdoor.org, both from outside this server; now it shows nothing
 * unless the deployment sets `Conf.CustomFooter`. An application's `footerHtml`
 * replaces it on the sign-in pages. `dark` is kept for the callers' sake.
 */
export function PoweredBy(_props: {dark?: boolean}) {
  if (Conf.CustomFooter !== null) {
    return <>{Conf.CustomFooter}</>;
  }
  return null;
}
