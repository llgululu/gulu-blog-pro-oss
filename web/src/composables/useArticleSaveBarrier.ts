import {ref} from 'vue'
import {createArticleSaveBarrier} from '@/utils/article-save-barrier'
export function useArticleSaveBarrier(){
 const core=createArticleSaveBarrier(), blockAutomaticSave=ref(false)
 return {blockAutomaticSave,trackSave:core.trackSave,async prepareGeneration(){blockAutomaticSave.value=true;await core.prepareGeneration()},markExplicitSaveSucceeded(){core.markExplicitSaveSucceeded();blockAutomaticSave.value=false}}
}
