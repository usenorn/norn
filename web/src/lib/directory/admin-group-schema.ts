import { z } from "zod";

export const adminGroupSchema = z.object({ adminGroup: z.string().trim().default("") });

export type AdminGroupInput = z.infer<typeof adminGroupSchema>;
