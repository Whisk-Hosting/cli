import { serve } from "inngest/astro";
import { functions } from "../../functions.js";
import { inngest } from "../../whisk.js";

export const { GET, POST, PUT } = serve({ client: inngest, functions });
