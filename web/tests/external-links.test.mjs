import { test } from 'node:test'
import assert from 'node:assert/strict'
import { parseExternalLinks, resolveExternalLinks, isSafeExternalURL } from '../src/utils/external-links.ts'

test('legacy social links retain titles, custom keys and email semantics', () => {
 assert.deepEqual(resolveExternalLinks({social_links:JSON.stringify({github:'https://github.com/example',email:'hello@example.com',twitter:'https://x.com/example',博客:'https://example.com'})}),[
  {id:'legacy-github',title:'GitHub',url:'https://github.com/example',icon:'github'},
  {id:'legacy-email',title:'Email',url:'mailto:hello@example.com',icon:'mail'},
  {id:'legacy-twitter',title:'Twitter',url:'https://x.com/example',icon:'message'},
  {id:'legacy-博客',title:'博客',url:'https://example.com',icon:'link'},
 ])
})

test('an explicit empty new list prevents deleted legacy links from reappearing',()=>{
 assert.deepEqual(resolveExternalLinks({external_links:'[]',social_links:{github:'https://github.com/example'}}),[])
})

test('new links preserve display order and custom titles with uploaded icons',()=>{
 const links=[{id:'b',title:'我的主页',url:'https://example.com',icon:'/uploads/icon.png'},{id:'a',title:'邮件联系',url:'mailto:hello@example.com',icon:'mail'},{id:'g',title:'GitHub',url:'https://github.com/example',icon:'si:github'}]
 assert.deepEqual(parseExternalLinks(JSON.stringify(links)),links)
 assert.deepEqual(resolveExternalLinks({external_links:links,social_links:{github:'https://github.com/example'}}),links)
})

test('invalid new config never destroys legacy public links or the site config',()=>{
 const valid={github:'https://github.com/example'}
 assert.equal(resolveExternalLinks({external_links:'{broken',social_links:valid})[0].title,'GitHub')
 assert.deepEqual(resolveExternalLinks({social_links:'{broken'}),[])
 assert.throws(()=>parseExternalLinks('[{}]'))
 assert.throws(()=>parseExternalLinks('null'))
 assert.throws(()=>parseExternalLinks('[{"id":"a","title":"a","url":"https://example.com"},{"id":"a","title":"b","url":"https://example.com"}]'))
})

test('link destinations and icon sources reject executable URL schemes',()=>{
 for(const url of ['javascript:alert(1)','data:text/html,test','//example.com','https://','mailto:','mailto:@example.com','https:example.com','https://example.com\n']) assert.equal(isSafeExternalURL(url),false,url)
 for(const url of ['https://example.com','http://localhost:8000/path','mailto:hello@example.com?subject=Hi']) assert.equal(isSafeExternalURL(url),true,url)
 assert.deepEqual(resolveExternalLinks({social_links:{bad:'javascript:alert(1)',email:'mailto:hello@example.com'}}),[{id:'legacy-email',title:'Email',url:'mailto:hello@example.com',icon:'mail'}])
 assert.throws(()=>parseExternalLinks('[{"id":"a","title":"A","url":"https://example.com","icon":"javascript:alert(1)"}]'))
 assert.throws(()=>parseExternalLinks('[{"id":"a","title":"A","url":"https://example.com","icon":"si:bad icon!"}]'))
})
