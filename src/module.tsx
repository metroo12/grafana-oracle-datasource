import React from 'react';
import { DataSourcePlugin, DataQuery, DataSourceJsonData, DataSourcePluginOptionsEditorProps, QueryEditorProps } from '@grafana/data';
import { DataSourceWithBackend } from '@grafana/runtime';
import { InlineField, Input, SecretInput, TextArea, Button } from '@grafana/ui';

interface OracleQuery extends DataQuery { rawSql: string; hide?: boolean; }
interface Options extends DataSourceJsonData { host?: string; port?: number; service?: string; username?: string; timeout?: number; maxRows?: number; }
interface Secrets { password?: string; }
class OracleDataSource extends DataSourceWithBackend<OracleQuery, Options> {
  getDefaultQuery(): Partial<OracleQuery> { return {rawSql: 'SELECT 1 AS VALUE FROM DUAL'}; }
  filterQuery(q: OracleQuery): boolean { return !q.hide && !!q.rawSql?.trim(); }
}
function ConfigEditor({options, onOptionsChange}: DataSourcePluginOptionsEditorProps<Options, Secrets>) {
  const set = <K extends keyof Options,>(key: K, value: Options[K]) => onOptionsChange({...options,jsonData:{...options.jsonData,[key]:value}});
  const j=options.jsonData;
  return <div>
    <InlineField label="Host" labelWidth={24}><Input width={36} value={j.host ?? ''} placeholder="oracle.example.local" onChange={e=>set('host',e.currentTarget.value)}/></InlineField>
    <InlineField label="Port" labelWidth={24}><Input width={36} type="number" value={j.port ?? 1521} onChange={e=>set('port',Number(e.currentTarget.value))}/></InlineField>
    <InlineField label="Service name" labelWidth={24}><Input width={36} value={j.service ?? ''} placeholder="ORCLPDB1" onChange={e=>set('service',e.currentTarget.value)}/></InlineField>
    <InlineField label="Username" labelWidth={24}><Input width={36} value={j.username ?? ''} onChange={e=>set('username',e.currentTarget.value)}/></InlineField>
    <InlineField label="Password" labelWidth={24}><SecretInput width={36} value={options.secureJsonData?.password ?? ''} isConfigured={!!options.secureJsonFields?.password} onChange={e=>onOptionsChange({...options,secureJsonData:{...options.secureJsonData,password:e.currentTarget.value}})} onReset={()=>onOptionsChange({...options,secureJsonFields:{...options.secureJsonFields,password:false},secureJsonData:{...options.secureJsonData,password:''}})}/></InlineField>
    <InlineField label="Query timeout (s)" labelWidth={24}><Input width={36} type="number" min={1} max={120} value={j.timeout ?? 30} onChange={e=>set('timeout',Number(e.currentTarget.value))}/></InlineField>
    <InlineField label="Maximum rows" labelWidth={24}><Input width={36} type="number" min={1} max={100000} value={j.maxRows ?? 10000} onChange={e=>set('maxRows',Number(e.currentTarget.value))}/></InlineField>
  </div>;
}
function QueryEditor({query,onChange,onRunQuery}: QueryEditorProps<OracleDataSource,OracleQuery,Options>) {
  return <div><TextArea rows={8} value={query.rawSql ?? ''} placeholder="SELECT 1 AS VALUE FROM DUAL" onChange={e=>onChange({...query,rawSql:e.currentTarget.value})}/><Button onClick={onRunQuery}>Run query</Button></div>;
}
export const plugin = new DataSourcePlugin<OracleDataSource,OracleQuery,Options,Secrets>(OracleDataSource).setConfigEditor(ConfigEditor).setQueryEditor(QueryEditor);
