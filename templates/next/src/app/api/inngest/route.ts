import { serve } from "inngest/next";
import { functions } from "../../../functions";
import { inngest } from "../../../whisk";

export const dynamic = "force-dynamic";
export const { GET, POST, PUT } = serve({ client: inngest, functions });
