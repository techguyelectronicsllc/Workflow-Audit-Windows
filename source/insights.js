// App returns only suggest questions. This code never reads application content.
// Keep this function self-contained so the report can also run from a local file.
function advice(a, b) {
  function group(value) {
    const name = String(value || '').trim().toLowerCase();
    if (!name) return '';
    if (/quickbooks|accounting/.test(name)) return 'billing';
    if (/excel|spreadsheet/.test(name)) return 'sheet';
    if (/outlook|thunderbird|e-?mail/.test(name)) return 'mail';
    if (/acrobat|pdf|foxit/.test(name)) return 'pdf';
    if (/chrome|edge|firefox|browser|opera|brave|vivaldi/.test(name)) return 'web';
    if (/teams|slack/.test(name)) return 'chat';
    if (/word|powerpoint/.test(name)) return 'document';
    if (/explorer|files/.test(name)) return 'folder';
    return 'other';
  }

  // The order of the return never establishes which app supplied information.
  const key = [group(a), group(b)].filter(Boolean).sort().join('/');
  function idea(title, question, action, test, safeguard, ...steps) {
    return {title, question, action, test, safeguard, steps};
  }

  switch (key) {
    case 'mail/sheet':
      return idea(
        'Try a standard service request',
        'Do emailed requests need another call before a job can go on the schedule?',
        'Try a short request template with the site, issue and preferred visit time.',
        'Compare follow-up calls and booking time on ten similar requests before and after.',
        'Keep an urgent service option for customers who cannot fill in every field.',
        'Check which details dispatch needs.',
        'Try the template on routine requests.',
        'Confirm details before booking.'
      );
    case 'sheet/web':
      return idea(
        'Test a reusable parts list',
        'Does quoting a job involve looking up the same parts on a supplier site?',
        'Try a short list of approved part numbers with links to current supplier listings.',
        'Time five comparable quotes each way and count part or price corrections.',
        'Verify current price, availability and model compatibility for each quote.',
        'Choose one common installation.',
        'List its usual parts and supplier links.',
        'Check each item against the current job.'
      );
    case 'billing/sheet':
      return idea(
        'Check for duplicate entry',
        'Does someone type labor or parts into both a worksheet and an invoice?',
        'If so, test preparing one draft invoice from approved work order lines.',
        'Compare preparation time and corrections on five invoices each way.',
        'Keep invoices in draft until someone checks the account, quantities and total.',
        'Match the job number to the account.',
        'Reuse approved lines in a test draft.',
        'Check for duplicate lines and invoices.'
      );
    case 'billing/mail':
      return idea(
        'Try a billing reply template',
        'Do customers often email for an invoice copy or payment status?',
        'Try a reusable reply with spaces for the invoice number and verified status.',
        'Compare time per reply and repeat inquiries on ten similar requests each way.',
        'Verify the recipient and payment status before sending any billing details.',
        'Identify one common billing question.',
        'Check the current invoice record.',
        'Review the completed draft before sending.'
      );
    case 'mail/pdf':
      return idea(
        'Check how attachments are handled',
        'Do estimates or signed work orders arrive as attachments that need filing?',
        'Try one naming rule using the job number, document type and revision.',
        'Time ten comparable lookups before and after and count outdated files opened.',
        'Keep original signed documents intact and restrict access to the job team.',
        'Match the attachment to an existing job.',
        'File the approved copy in the job folder.',
        'Check that the current version is clear.'
      );
    case 'billing/pdf':
      return idea(
        'Try a billing checklist',
        'Are signed work orders checked against draft invoices?',
        'If so, put the fields to compare in the order they appear on the work order.',
        'Compare review time and corrections on five similar invoices each way.',
        'Keep the required sign-off and flag conflicting figures for review.',
        'Match job and account numbers.',
        'Compare approved labor and materials.',
        'Resolve differences before release.'
      );
    case 'billing/web':
      return idea(
        'Check the path from job to invoice',
        'Does billing depend on a completed job in a separate web app?',
        'Test a ready-for-billing checklist that follows the job number across both systems.',
        'Compare missing details and time to draft on ten jobs before and after.',
        'Verify approval and check for an existing invoice before billing.',
        'Choose one completed service call.',
        'List the details needed to bill it.',
        'Check those details when the job closes.'
      );
    case 'chat/mail':
    case 'chat/web':
    case 'chat/sheet':
    case 'billing/chat':
      return idea(
        'Test a clearer handoff',
        'Do office staff and technicians use messages to confirm who acts next?',
        'Try a handoff with a job number, next action, owner and due time.',
        'Count missed handoffs and time to acceptance across two similar weeks.',
        'Keep the current escalation route for urgent calls.',
        'Choose one repeat handoff.',
        'Name the next owner and deadline.',
        'Confirm acceptance or follow up.'
      );
    case 'document/mail':
    case 'document/sheet':
    case 'document/web':
    case 'document/pdf':
      return idea(
        'Try one approved estimate template',
        'Do similar installations use the same scope or warranty wording?',
        'Test a reusable scope for one common job type with editable equipment and labor fields.',
        'Compare drafting time and revisions on five similar proposals each way.',
        'Check prices, model numbers, exclusions and terms before release.',
        'Choose a common job type.',
        'Separate fixed wording from job details.',
        'Review a draft against the site notes.'
      );
    case 'folder/mail':
    case 'folder/pdf':
    case 'document/folder':
    case 'folder/web':
    case 'folder/sheet':
      return idea(
        'Try one home for job documents',
        'Does finding the current drawing, photo or estimate take several attempts?',
        'Test a consistent job folder with a clearly marked current revision.',
        'Compare lookup time and wrong versions opened on ten similar jobs each way.',
        'Preserve required originals and existing access restrictions.',
        'Identify the official job folder.',
        'Mark the approved revision clearly.',
        'Ask a teammate to locate it.'
      );
    case 'pdf/sheet':
    case 'pdf/web':
      return idea(
        'Check the equipment list',
        'Does a quote require matching model numbers from plans or specification sheets?',
        'Try a short equipment schedule that references the approved plan revision.',
        'Compare lookup time and model corrections across five similar quotes each way.',
        'Recheck any substitutions against current plans and equipment requirements.',
        'Identify the approved revision.',
        'Match each item to its room or zone.',
        'Flag missing models for review.'
      );
    case 'mail/web':
      return idea(
        'Review the booking process',
        'Are visit requests and confirmations moving between email and a web calendar?',
        'Test a standard confirmation draft with the visit window and access instructions.',
        'Compare preparation time and scheduling corrections across ten visits each way.',
        'Check the recipient, site and live schedule before confirming.',
        'Check the requested visit window.',
        'Verify the available technician.',
        'Review the confirmation before sending.'
      );
    default:
      if (!key.includes('/')) {
        return idea(
          'Review one typical job',
          'Which step, if any, would the team like to simplify?',
          'Walk through one representative job before choosing a change.',
          'Check whether the same issue appears on three more jobs.',
          'Time in an app alone cannot reveal the task or its difficulty.',
          'Pick a typical job.',
          'Ask what the work should produce.',
          'Verify any obstacle on similar work.'
        );
      }
      return idea(
        'Review a repeated switch',
        'Do these apps support the same job, a required check or separate tasks?',
        'Walk through one example. If a detail is entered twice, test reusing a verified value.',
        'Compare time and corrections on five similar jobs before and after a trial.',
        'Switches alone cannot establish duplicate work. Preserve required checks.',
        'Confirm whether both apps serve the same job.',
        'Identify any information entered twice.',
        'Test one change and check the result.'
      );
  }
}
