import { Field, FieldDescription, FieldLabel } from '@/components/shadcn/field';
import { Select, SelectContent, SelectItem, SelectSeparator, SelectTrigger, SelectValue } from '@/components/shadcn/select';

// MailboxZoneField picks the zone a mailbox sends from, once its domain has zones. The form keeps an empty zone_id for
// the server's own address.
export default function MailboxZoneField({ formik, zones }) {
    if (zones.length < 1) return null;

    return (
        <Field>
            <FieldLabel htmlFor="zone_id">Sending zone</FieldLabel>
            <Select value={formik.values.zone_id || 'server'} onValueChange={(value) => formik.setFieldValue('zone_id', value === 'server' ? '' : value)}>
                <SelectTrigger id="zone_id" className="w-full">
                    <SelectValue />
                </SelectTrigger>
                <SelectContent>
                    <SelectItem value="server">Server default</SelectItem>
                    <SelectSeparator />
                    {zones.map((zone) => <SelectItem key={zone.id} value={zone.id}>{zone.name} ({zone.ipv4})</SelectItem>)}
                </SelectContent>
            </Select>
            <FieldDescription>The address its email leaves from, including email sent from its address through the API.</FieldDescription>
        </Field>
    );
}